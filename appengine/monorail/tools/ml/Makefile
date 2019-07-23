# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
# Or at https://developers.google.com/open-source/licenses/bsd

# Use 'make help' for a list of commands.

default: help

help:
    @echo "Available commands:"
    @sed -n '/^[a-zA-Z0-9_.]*:/s/:.*//p' <Makefile

train_local_spam:
ifndef OUTPUT_DIR
    OUTPUT_DIR=/tmp/monospam-local-training
endif
ifndef TRAIN_FILE
    $(error TRAIN_FILE not set)
endif
    gcloud ml-engine local train \
        --package-path trainer/ \
        --module-name trainer.task \
        --job-dir $(OUTPUT_DIR) \
        -- \
        --train-steps 1000 \
        --verbosity DEBUG \
        --train-file $(TRAIN_FILE) \
        --trainer-type spam

predict_local_spam:
ifndef MODEL_DIR
    TIMESTAMP=$(date +%s)
    MODEL_DIR=/tmp/monospam-local-training/export/Servo/{TIMESTAMP}/
endif
    ./spam.py local-predict
    gcloud ml-engine local predict \
    --model-dir $(MODEL_DIR) \
    --json-instances /tmp/instances.json

train_from_prod_data_spam:
ifndef OUTPUT_DIR
    OUTPUT_DIR=/tmp/monospam-local-training
endif
    gcloud ml-engine local train \
        --package-path trainer/ \
        --module-name trainer.task \
        --job-dir $OUTPUT_DIR \
        -- \
        --train-steps 1000 \
        --verbosity DEBUG \
        --gcs-bucket monorail-prod.appspot.com \
        --gcs-prefix spam_training_data \
        --trainer-type spam

submit_train_job_spam:
    gcloud init
    TIMESTAMP=$(date +%s)
    JOB_NAME=spam_trainer_$TIMESTAMP
    gcloud ml-engine jobs submit training $JOB_NAME \
        --package-path trainer/ \
        --module-name trainer.task \
        --runtime-version 1.2 \
        --job-dir gs://monorail-prod-mlengine/$JOB_NAME \
        --region us-central1 \
        -- \
        --train-steps 1000 \
        --verbosity DEBUG \
        --gcs-bucket monorail-prod.appspot.com \
        --gcs-prefix spam_training_data \
        --trainer-type spam

upload_model_prod_spam:
ifndef MODEL_BINARIES:
    $(error MODEL_BINARIES not set)
endif
    TIMESTAMP=$(date +%s)
    JOB_NAME=spam_trainer_$TIMESTAMP
    gsutil ls -r gs://monorail-prod-mlengine/$JOB_NAME
    VERSION=v_$TIMESTAMP
    gcloud ml-engine versions create $VERSION \
        --model spam_only_words \
        --origin ${MODEL_BINARIES} \
        --runtime-version 1.2
    gcloud ml-engine versions set-default $VERSION --model spam_only_words

submit_pred_spam:
ifndef SUMMARY_PATH:
    $(error SUMMARY_PATH not set)
endif
ifndef CONTENT_PATH:
    $(error CONTENT_PATH not set)
endif
    ./spam.py predict --summary SUMMARY_PATH --content CONTENT_PATH


train_from_prod_data_component:
ifndef OUTPUT_DIR
    OUTPUT_DIR=/tmp/monocomp-local-training
endif
    rm -rf $OUTPUT_DIR
    gcloud ml-engine local train \
        --package-path trainer/ \
        --module-name trainer.task \
        --job-dir $OUTPUT_DIR \
        -- \
        --train-steps 10000 \
        --eval-steps 1000 \
        --verbosity DEBUG \
        --gcs-bucket monorail-prod.appspot.com \
        --gcs-prefix component_training_data \
        --trainer-type component

submit_train_job_component:
    gcloud init
    TIMESTAMP=$(date +%s)
    JOB_NAME=component_trainer_$TIMESTAMP
    gcloud ml-engine jobs submit training $JOB_NAME \
        --package-path trainer/ \
        --module-name trainer.task \
        --runtime-version 1.2 \
        --job-dir gs://monorail-prod-mlengine/$JOB_NAME \
        --region us-central1 \
        --scale-tier custom \
        --config config.json \
        -- \
        --train-steps 10000 \
        --eval-steps 1000 \
        --verbosity DEBUG \
        --gcs-bucket monorail-prod.appspot.com \
        --gcs-prefix component_training_data \
        --trainer-type component

upload_model_prod_component:
ifndef MODEL_BINARIES:
    $(error MODEL_BINARIES not set)
endif
    TIMESTAMP=$(date +%s)
    JOB_NAME=component_trainer_$TIMESTAMP
    gsutil ls -r gs://monorail-prod-mlengine/$JOB_NAME
    VERSION=v_$TIMESTAMP
    gcloud ml-engine versions create $VERSION \
        --model component_top_words \
        --origin $MODEL_BINARIES \
        --runtime-version 1.2
    gcloud ml-engine versions set-default $VERSION --model component_top_words

submit_pred_component:
ifndef CONTENT_PATH:
    $(error CONTENT_PATH not set)
endif
    ./component.py --project monorail-prod --content CONTENT_PATH


### Local Training in TF 2.0

tf2_train_local_spam:
ifndef TRAIN_FILE:
    $(error TRAIN_FILE not set)
endif
ifndef OUTPUT_DIR:
    OUTPUT_DIR=/tmp/monospam-local-training/
endif
    python3 ./task.py \
        --train-file $TRAIN_FILE \
        --job-dir $OUTPUT_DIR \
        --train-steps 1000 \
        --verbosity DEBUG \
        --trainer-type spam

tf2_train_local_component:
ifndef TRAIN_FILE:
    $(error TRAIN_FILE not set)
endif
ifndef OUTPUT_DIR:
    OUTPUT_DIR=/tmp/monocomp-local-training/
endif
    python3 ./task.py \
    --train-file $TRAIN_FILE \
    --job-dir $OUTPUT_DIR \
    --train-steps 10000 \
    --eval-steps 1000 \
    --verbosity DEBUG \
    --trainer-type component
