# Monorail Spam Classifier

Monorail checks user content for spam using the methods `services.spam.ClassifyIssue` and `services.spam.ClassifyComment` in [services/issue_svc.py](../../services/issue_svc.py).

The classifier used in production is based on [Cloud Prediction API](https://cloud.google.com/prediction/docs/) which is deprecated. It is managed with ['spam.py'](spam.py).

A replacement classifier using ML Engine is being built. See below for details.

## Trainer

The trainer is a Python module that does the following:

1. Download all spam export training data from GCS
2. Define a TensorFlow Estimator and Experiment

ML Engine uses the high-level [`learn_runner`](https://www.tensorflow.org/api_docs/python/tf/contrib/learn/learn_runner/run) API (see [`trainer/task.py`](trainer/task.py) which allows it to train, evaluate, and predict against a model saved in GCS.

Note: you must be logged into the `monorail-staging` project with `gcloud` in order to run any of the below commands.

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
OUTPUT_DIR=/tmp/monospam-local-training
rm -rf $OUTPUT_DIR
gcloud ml-engine local train \
    --package-path trainer/ \
    --module-name trainer.task \
    --job-dir $OUTPUT_DIR \
    -- \
    --train-steps 1000 \
    --verbosity DEBUG \
    --train-file $TRAIN_DATA_DIR/2017-09-14
```

Note: by default if `--train-file` is not passed the trainer will attempt to download fresh training data from GCS. Passing `--train-file` while training locally is convenient for speeding up the process.

TODO: Maybe have two separate examples of `local train`? One for testing the command and one that trains a real model?

To train on live data:

```sh
OUTPUT_DIR=/tmp/monospam-local-training
rm -rf $OUTPUT_DIR
gcloud ml-engine local train \
    --package-path trainer/ \
    --module-name trainer.task \
    --job-dir $OUTPUT_DIR \
    -- \
    --train-steps 1000 \
    --verbosity DEBUG \
    --gcs-bucket monorail-staging.appspot.com \
    --gcs-prefix spam_training_data
```

### Submit a local prediction

TODO: flesh this out

```sh
gcloud ml-engine local predict --model-dir $OUTPUT_DIR/export/Servo/{TIMESTAMP}/ --json-instances /tmp/instances.json
```

### Manually training the model

This will run a job and output a trained model to GCS. Job names must be unique.
To submit a training job manually, run:

```sh
TIMESTAMP=$(date +%s)
JOB_NAME=spam_trainer_$TIMESTAMP
gcloud ml-engine jobs submit training $JOB_NAME \
    --package-path trainer/ \
    --module-name trainer.task \
    --runtime-version 1.2 \
    --job-dir gs://monorail-staging-mlengine/$JOB_NAME \
    --region us-central1 \
    -- \
    --train-steps 1000 \ # reduce this for quicker debugging
    --verbosity DEBUG
```

### Promoting a model to production

The model binary should be saved at a URL such as:

```sh
VERSION=v_$TIMESTAMP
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
