# Manually training the model

To submit a training job manually, run:

```sh
JOB_NAME=spam-training
gcloud ml-engine jobs submit training $JOB_NAME \
    --package-path trainer/ \
    --module-name trainer.task \
    --job-dir gs://monorail-staging-mlengine/$JOB_NAME \
    --region us-central1 \
    -- \
    --train-files $TRAIN_DATA \
    --eval-files $EVAL_DATA \
    --train-steps 1000 \
    --verbosity DEBUG
```
