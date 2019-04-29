#!/usr/bin/env python2
import collections
import os
import json
import sys
import urlparse

from google.protobuf import text_format
from infra.libs.buildbucket.proto.config import config_pb2
from infra.libs.buildbucket.proto.config import milo_pb2
from infra.libs.buildbucket.proto.config import notify_pb2
from infra.libs.buildbucket.proto.config import project_config_pb2
from infra.libs.protoutil import multiline_proto


def str_to_str(s):
    return '"%s"' % s.replace('"', r'\"')


def list_to_str(l):
    stringified_items = []
    for i in l:
        if isinstance(i, basestring):
            stringified_items.append(str_to_str(i))
        else:
            stringified_items.append(str(i))
    return '[%s]' % ','.join(stringified_items)


def dict_to_str(d):
    output = '{'
    for k, v in d.iteritems():
        output += '"%s": ' % k
        if isinstance(v, list):
            output += '%s, ' % list_to_str(v)
        elif isinstance(v, dict):
            output += '%s, ' % dict_to_str(v)
        elif isinstance(v, basestring):
            output += '%s, ' % str_to_str(v)
        else:
            output += '%s, ' % v
    output += '}'
    return output


def secs_to_duration(secs):
    if not (secs % 3600):
        return '%d * time.hour' % (secs / 3600)
    elif not (secs % 60):
        return '%d * time.minute' % (secs / 60)
    else:
        return '%d * time.second' % secs


def service_account_to_str(service_account):
    if service_account.endswith('@fuchsia-infra.iam.gserviceaccount.com'):
        return 'fuchsia_infra_account(%s)' % str_to_str(
            service_account[:-len('@fuchsia-infra.iam.gserviceaccount.com')])

    return str_to_str(service_account)


def gen_builder(builder, bucket, scheduler_job, notifiers):
    output = 'luci.builder('
    output += 'name=%s, ' % str_to_str(builder.name)
    output += 'bucket=%s, ' % str_to_str(bucket)
    if builder.caches:
        output += 'caches=['
        for cache in builder.caches:
            output += 'swarming.cache(%s, name=%s), ' % (str_to_str(
                cache.path), str_to_str(cache.name))
        output += '], '
    if builder.dimensions:
        dimensions_dict = {}
        for dim in builder.dimensions:
            split_i = dim.find(':')
            key, val = dim[:split_i], dim[split_i + 1:]
            dimensions_dict[key] = val
        output += 'dimensions=%s, ' % dict_to_str(dimensions_dict)
    output += 'executable=luci.recipe(name=%s, ' % str_to_str(
        builder.recipe.name)
    output += 'cipd_package=%s,' % str_to_str(builder.recipe.cipd_package)
    if builder.recipe.cipd_package != u'refs/heads/master':
        output += 'cipd_version=%s), ' % str_to_str(
            builder.recipe.cipd_version)
    output += 'execution_timeout=%s, ' % secs_to_duration(
        builder.execution_timeout_secs)
    if builder.expiration_secs:
        output += 'expiration_timeout=%s, ' % secs_to_duration(
            builder.expiration_secs)
    if notifiers:
        output += 'notifies = ['
        for n in notifiers:
            output += notifier(n)
            output += ',\n'
        output += '],\n'
    if builder.priority:
        output += 'priority=%d, ' % builder.priority
    if builder.recipe.properties_j:
        props_dict = {}
        for prop in builder.recipe.properties_j:
            split_i = prop.find(':')
            key, val_json = prop[:split_i], prop[split_i + 1:]
            props_dict[key] = json.loads(val_json)
        output += 'properties=%s, ' % dict_to_str(props_dict)
    if scheduler_job:
        if scheduler_job.schedule:
            output += 'schedule=%s, ' % str_to_str(scheduler_job.schedule)
        if scheduler_job.HasField('triggering_policy'):
            output += (
                'triggering_policy=scheduler.policy(\n'
                # Not technically correct in all cases, but works for us.
                'kind=scheduler.GREEDY_BATCHING_KIND,\n'
                'max_concurrent_invocations=%d,\n'
                'max_batch_size=%d),\n') % (
                    scheduler_job.triggering_policy.max_concurrent_invocations,
                    scheduler_job.triggering_policy.max_batch_size)
    output += 'service_account=%s, ' % service_account_to_str(
        builder.service_account)
    if builder.swarming_tags:
        output += 'swarming_tags=%s, ' % list_to_str(builder.swarming_tags)
    output += ')\n'
    return output


def notifier(n):
    output = '\n'
    if len(n.notifications) != 1:
        raise ValueError('Unexpected notifier.notifications: %s' % n.name)
    notification = n.notifications[0]
    output += 'luci.notifier('
    output += 'name=%s, ' % str_to_str(n.builders[0].name + '-notifier')
    if notification.on_change:
        output += 'on_status_change=True, '
    if notification.on_success:
        output += 'on_success=True, '
    if notification.on_failure:
        output += 'on_failure=True, '
    if notification.on_new_failure:
        output += 'on_new_failure=True, '
    builder_strs = ['%s/%s' % (b.bucket, b.name) for b in n.builders]
    output += 'notified_by=%s, ' % list_to_str(builder_strs)
    if notification.email.recipients:
        output += 'notify_emails=%s, ' % list_to_str(
            notification.email.recipients)
    if notification.HasField('notify_blamelist'):
        output += 'notify_blamelist=True, '
    if notification.template:
        output += 'template=%s' % str_to_str(notification.template)
    output += ')'
    return output


def buildbucket(bb_path, scheduler_path, notify_path):
    scheduler_cfg = scheduler_cfg_from_path(scheduler_path)
    builder_name_to_jobs = collections.defaultdict(list)
    for job in scheduler_cfg.job:
        builder_name_to_jobs[job.buildbucket.builder].append(job)
    with open(notify_path) as f:
        notify_pbtext = multiline_proto.parse_multiline(f.read())
    notify_cfg = notify_pb2.ProjectConfig()
    text_format.Merge(notify_pbtext, notify_cfg)
    output = ''
    bucket_slash_builder_to_notifiers = collections.defaultdict(list)
    for n in notify_cfg.notifiers:
        # output += notifier(n)
        for builder in n.builders:
            bucket_slash_builder_to_notifiers['%s/%s' %
                                              (builder.bucket,
                                               builder.name)].append(n)

    output += '\n'
    with open(bb_path) as f:
        bb_pbtext = multiline_proto.parse_multiline(f.read())
    project_cfg = project_config_pb2.BuildbucketCfg()
    text_format.Merge(bb_pbtext, project_cfg)
    for bucket in project_cfg.buckets:
        for builder in bucket.swarming.builders:
            scheduler_job = None
            for job in builder_name_to_jobs[builder.name]:
                bucket_name = job.buildbucket.bucket[len('luci.turquoise.'):]
                if (bucket_name == bucket.name):
                    scheduler_job = job
            notifiers = bucket_slash_builder_to_notifiers['%s/%s' %
                                                          (bucket.name,
                                                           builder.name)]
            output += gen_builder(builder, bucket.name, scheduler_job,
                                  notifiers)
    print(output)


def gen_trigger(trigger, job_name_to_job):
    output = 'luci.gitiles_poller('
    output += 'name=%s, ' % str_to_str(trigger.id)
    bucket = None
    triggers_strs = []
    for triggered_job in trigger.triggers:
        buildbucket = job_name_to_job[triggered_job].buildbucket
        next_bucket = buildbucket.bucket[len('luci.turquoise.'):]
        if bucket and next_bucket != bucket:
            raise ValueError('%s != %s, %s' %
                             (bucket, next_bucket, triggered_job))
        bucket = next_bucket
        triggers_strs.append("%s/%s" % (bucket, buildbucket.builder))
    output += 'bucket=%s, ' % str_to_str(bucket)
    output += 'repo=%s, ' % str_to_str(trigger.gitiles.repo)
    if trigger.gitiles.refs and not (
            len(trigger.gitiles.refs) == 1
            and trigger.gitiles.refs[0] == 'refs/heads/master'):
        refs = [
            r[len('regexp:'):] if r.startswith('regexp:') else r
            for r in trigger.gitiles.refs
        ]
        output += 'refs=%s ,' % list_to_str(refs)
    output += 'triggers=%s)\n' % list_to_str(triggers_strs)
    return output


def scheduler_cfg_from_path(input_path):
    with open(input_path) as f:
        pbtext = multiline_proto.parse_multiline(f.read())
    project_cfg = config_pb2.ProjectConfig()
    text_format.Merge(pbtext, project_cfg)
    return project_cfg


def scheduler(input_path):
    project_cfg = scheduler_cfg_from_path(input_path)
    output = '\n'
    job_name_to_job = {}
    for job in project_cfg.job:
        job_name_to_job[job.id] = job
    for trigger in project_cfg.trigger:
        output += gen_trigger(trigger, job_name_to_job)
    print(output)


def list_view(console):
    output = ''
    output += 'luci.list_view('
    output += 'name=%s, ' % str_to_str(console.id)
    if console.name != console.id:
        output += 'title=%s, ' % str_to_str(console.name)
    output += ')\n'
    for builder in console.builders:
        output += 'luci.list_view_entry('
        output += 'builder=%s, ' % str_to_str(
            builder.name[0][len('buildbucket/luci.turquoise.'):])
        output += 'list_view=%s, ' % str_to_str(console.id)
        output += ')\n'
    return output


def console_view(console):
    output = ''
    output += 'luci.console_view('
    output += 'name=%s, ' % str_to_str(console.id)
    output += 'header=CONSOLE_HEADER, '
    output += 'repo=%s, ' % str_to_str(console.repo_url)
    output += 'refs=%s, ' % list_to_str(console.refs)
    if console.name != console.id:
        output += 'title=%s, ' % str_to_str(console.name)
    output += ')\n'
    for builder in console.builders:
        output += 'luci.console_view_entry('
        output += 'builder=%s, ' % str_to_str(
            builder.name[0][len('buildbucket/luci.turquoise.'):])
        if not builder.category:
            raise ValueError(builder.name[0])
        if builder.name[
                0] == u'buildbucket/luci.turquoise.global.roller/chromecast-roller':
            import pdb
            pdb.set_trace()
        output += 'category=%s, ' % str_to_str(builder.category)
        output += 'console_view=%s, ' % str_to_str(console.id)
        output += 'short_name=%s, ' % str_to_str(builder.short_name)
        output += ')\n'
    return output


def milo(input_path):
    with open(input_path) as f:
        pbtext = multiline_proto.parse_multiline(f.read())
    milo_cfg = milo_pb2.Project()
    text_format.Merge(pbtext, milo_cfg)
    output = '\n'
    for console in milo_cfg.consoles:
        output += '\n'
        if console.builder_view_only:
            output += list_view(console)
        else:
            output += console_view(console)
    print output


def fix_luci_scheduler(input_path):
    project_cfg = scheduler_cfg_from_path(input_path)
    builder_name_to_jobs = collections.defaultdict(list)
    for job in project_cfg.job:
        if job.schedule == 'triggered':
            job.ClearField('schedule')
        builder_name_to_jobs[job.buildbucket.builder].append(job)
    old_to_new_job_id = {}
    for builder_name, jobs in builder_name_to_jobs.iteritems():
        if len(jobs) > 1:
            for job in jobs:
                new_id = '%s-%s' % (
                    job.buildbucket.bucket[len('luci.turquoise.'):],
                    job.buildbucket.builder)
                old_to_new_job_id[job.id] = new_id
                job.id = new_id
        else:
            new_id = jobs[0].buildbucket.builder
            old_to_new_job_id[jobs[0].id] = new_id
            jobs[0].id = new_id
    for trigger in project_cfg.trigger:
        repo_url = urlparse.urlparse(trigger.gitiles.repo)
        trigger.id = '%s-%s-gitiles-trigger' % (repo_url.netloc.split(
            '.')[0], '-'.join(repo_url.path[1:].split('/')))
        for i, triggered_job in enumerate(trigger.triggers):
            new_id = old_to_new_job_id.get(triggered_job, triggered_job)
            trigger.triggers[i] = new_id
    print(text_format.MessageToString(project_cfg, as_utf8=True))


def main(args):
    if os.path.basename(args[0]) == 'luci-scheduler.cfg':
        fix_luci_scheduler(args[0])
    else:
        buildbucket(args[0], args[1], args[2])
        scheduler(args[1])
        milo(args[3])


if __name__ == '__main__':
    main(sys.argv[1:])
