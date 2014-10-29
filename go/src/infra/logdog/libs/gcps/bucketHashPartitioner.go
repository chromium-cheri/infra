// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gcps

import (
	"crypto/sha1"
	"fmt"
	"hash"
	"math"
	"math/big"
)

// Object that selects a bucket name given its index.
type BucketName interface {
	// Given a base name and a bucket index, return the indexed bucket name.
	GetBucketName(base string, index int) string
}

// A BucketName implementation that appends the bucket index to the end of the name.
type NumberedBucketName struct{}

func (bn *NumberedBucketName) GetBucketName(base string, index int) string {
	return fmt.Sprintf("%s.%d", base, index)
}

// Partitioner implementation that chooses its partition by appending a bucket qualifier to a
// base string.
type BucketHashPartitioner struct {
	Name       string // The base partition name.
	Selector   string // The value to use for partition selection.
	Partitions int64  // The number of partitions.

	BucketName BucketName // The bucket naming scheme.
	Hash       hash.Hash  // The hash function to use; if zero, SHA1 will be used.
}

// Implements Partitioner.
func (bhp *BucketHashPartitioner) GetTopic() Topic {
	index := bhp.getPartitionIndex()

	bucketName := bhp.BucketName
	if bucketName == nil {
		bucketName = new(NumberedBucketName)
	}
	return Topic(bucketName.GetBucketName(bhp.Name, index))
}

// Returns the partition index for the Selector.
func (bhp *BucketHashPartitioner) getPartitionIndex() int {
	// If there are an invalid number of partitions, return index 0.
	partitions := bhp.Partitions
	if partitions < 0 {
		return 0
	}

	// Identify the bucket index.
	hash := bhp.Hash
	if hash == nil {
		hash = sha1.New()
	} else {
		hash.Reset()
	}

	hashValue := big.NewInt(0)
	hash.Write([]byte(bhp.Selector))
	hashValue.SetBytes(hash.Sum(nil))

	partitionIndex := big.NewInt(0).Mod(hashValue, big.NewInt(int64(partitions)))
	value := partitionIndex.Uint64()
	if value < 0 || value > math.MaxInt32 {
		panic("Illegal partition value.")
	}
	return int(value)
}
