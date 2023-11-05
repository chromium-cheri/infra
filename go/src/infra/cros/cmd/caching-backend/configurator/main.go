// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"html/template"
	"log"
	"slices"
	"time"

	k8sMetaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sApplyCoreV1 "k8s.io/client-go/applyconfigurations/core/v1"
	k8sApplyMetaV1 "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/client-go/kubernetes"
	k8sTypedCoreV1 "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/rest"
)

var (
	namespace         = flag.String("namespace", "skylab", "the namespace of caching service")
	appLabel          = flag.String("app-label", "caching-nginx", "the app label of the pods we try to monitor")
	cmName            = flag.String("configmap-name", "caching-config", "the config map name")
	serviceIP         = flag.String("service-ip", "", "the caching service service IP")
	servicePort       = flag.Uint("service-port", 8082, "the caching service service port")
	l7Port            = flag.Uint("l7-port", 8083, "the port for L7 balancing")
	cacheSizeInGB     = flag.Uint("nginx-cache-size", 750, "The size of nginx cache in GB.")
	serviceInterface  = flag.String("service-interface", "bond0", "The interface keepalived listens on.")
	otelTraceEndpoint = flag.String("otel-trace-endpoint", "", "The OTel collector endpoint. e.g. http://127.0.0.1:4317")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Error: %s", err)
	}
	log.Printf("Done")
}

func innerMain() error {
	flag.Parse()
	clientset, err := getK8sClientSet()
	if err != nil {
		return err
	}
	ips, err := getPodIPs(clientset.CoreV1().Pods(*namespace), *appLabel)
	if err != nil {
		return err
	}
	nd := nginxConfData{
		CacheSizeInGB:     int(*cacheSizeInGB),
		Port:              int(*servicePort),
		L7Servers:         ips,
		L7Port:            int(*l7Port),
		OtelTraceEndpoint: *otelTraceEndpoint,
	}
	nginxConf, err := buildConfig("nginx", nginxTemplate, nd)
	if err != nil {
		return err
	}

	kd := keepalivedConfData{
		ServiceIP:   *serviceIP,
		ServicePort: int(*servicePort),
		Interface:   *serviceInterface,
		RealServers: ips,
	}
	keepalivedConf, err := buildConfig("keepalived", keepalivedTempalte, kd)
	if err != nil {
		return err
	}

	kind := "ConfigMap"
	version := "v1"
	cm := k8sApplyCoreV1.ConfigMapApplyConfiguration{
		TypeMetaApplyConfiguration: k8sApplyMetaV1.TypeMetaApplyConfiguration{
			Kind:       &kind,
			APIVersion: &version,
		},
		ObjectMetaApplyConfiguration: &k8sApplyMetaV1.ObjectMetaApplyConfiguration{
			Name:      cmName,
			Namespace: namespace,
		},
		Data: map[string]string{
			"service-ip":      *serviceIP,
			"service-port":    fmt.Sprintf("%d", *servicePort),
			"keepalived.conf": keepalivedConf,
			"nginx.conf":      nginxConf,
		},
	}
	kc := clientset.CoreV1().ConfigMaps(*namespace)
	_, err = kc.Apply(context.Background(), &cm, k8sMetaV1.ApplyOptions{FieldManager: "caching-configurator"})
	return err
}

type nginxConfData struct {
	CacheSizeInGB     int
	Port              int
	L7Servers         []string
	L7Port            int
	OtelTraceEndpoint string
}

type keepalivedConfData struct {
	ServiceIP   string
	ServicePort int
	RealServers []string
	Interface   string
}

func getK8sClientSet() (*kubernetes.Clientset, error) {
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("get K8s client set: %s", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, fmt.Errorf("get K8s client set: %s", err)
	}
	return clientset, nil
}

func getPodIPs(p k8sTypedCoreV1.PodInterface, appLabel string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pods, err := p.List(ctx,
		k8sMetaV1.ListOptions{
			LabelSelector: fmt.Sprintf("app=%s", appLabel),
			FieldSelector: "status.phase=Running",
		})
	if err != nil {
		log.Printf("List pods (app=%s): %s", appLabel, err)
		return nil, err
	}
	var ips []string
	for _, p := range pods.Items {
		ips = append(ips, p.Status.PodIP)
	}
	slices.Sort(ips) // sort to keep it stable
	log.Printf("Found pod ip (app=%s&status=Running): %v", appLabel, ips)

	return ips, nil
}

// buildConfig generates the final template data.
func buildConfig(templateName, configTmpl string, configData interface{}) (string, error) {
	var buf bytes.Buffer
	tmpl := template.Must(template.New(templateName).Parse(configTmpl))
	if err := tmpl.Execute(&buf, configData); err != nil {
		return "", fmt.Errorf("build config: %s", err)
	}
	return buf.String(), nil
}
