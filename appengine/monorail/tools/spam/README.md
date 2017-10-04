# Monorail Spam Classifier

Monorail checks user content for spam in two places:

- [services/issue_svc.py#517](../../services/issue_svc.py#517)
- [services/issue_svc.py#1587](../../services/issue_svc.py#1587)


The classifier used in production is based on [Cloud Prediction API](https://cloud.google.com/prediction/docs/) which is deprecated. See ['spam.py'](spam.py) for details.

A replacement classifier using ML Engine is being built. See below for details.

## Trainer

The trainer is a Python module that does the following:

1. Download all spam export training data from GCS
2. Define a TensorFlow Estimator and Experiment

ML Engine uses the high-level [`learn_runner`](https://www.tensorflow.org/api_docs/python/tf/contrib/learn/learn_runner/run) API (see [`trainer/task.py`](trainer/task.py)).

### Run locally

Before running a training job locally, it is recommended to download some
test data locally.

```sh
TRAIN_DATA_DIR={fill this in}
gsutil cp gs://monorail-staging-mlengine/data/spam_training_data/2017-09-14 $TRAIN_DATA_DIR
gsutil cp gs://monorail-staging-mlengine/data/spam_training_data/2017-09-15 $TRAIN_DATA_DIR
```

To kick off the local job, run:

```sh
gcloud ml-engine local train \
    --package-path trainer/ \
    --module-name trainer.task \
    --job-dir /tmp/monospam-local-training \
    -- \
    --train-steps 1000 \
    --verbosity DEBUG \
    --train-files \
        $TRAIN_DATA_DIR/2017-09-14 \
        $TRAIN_DATA_DIR/2017-09-15
```

### Manually training the model

This will run a job and output a trained model to GCS. Job names must be unique.
To submit a training job manually, run:

```sh
JOB_NAME=spam_trainer_$(date +%s) \
gcloud ml-engine jobs submit training $JOB_NAME \
    --package-path trainer/ \
    --module-name trainer.task \
    --runtime-version 1.2 \
    --job-dir gs://monorail-staging-mlengine/$JOB_NAME \
    --region us-central1 \
    -- \
    --train-steps 1000 \
    --verbosity DEBUG \
    --train-files \
        gs://monorail-staging-mlengine/data/spam_training_data/2017-09-14 \
        gs://monorail-staging-mlengine/data/spam_training_data/2017-09-15
```

### Promoting a model to production

The model binary should be saved at a URL such as:

```sh
VERSION=v2
MODEL_BINARIES=gs://monorail-staging-mlengine/spam_trainer_1507059720/export/Servo/1507060043/
gcloud ml-engine versions create $VERSION \
    --model spam \
    --origin $MODEL_BINARIES \
    --runtime-version 1.2
```

To promote to production, set that model as default.

```sh
gcloud ml-engine versions set-default $VERSION --model spam
```

## Submit a prediction

Use the script [`test_prediction.py`](test_prediction.py) to make predictions from the command line. It will prompt for a subject and content.

```sh
$ python test_prediction.py
Summary: A summary that might be spam
Description: A description that may or may not be spam
{u'predictions': [{u'classes': [u'0', u'1'], u'scores': [0.4986788034439087, 0.5013211965560913]}]}
```
