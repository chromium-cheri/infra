import kfp
from kfp import dsl
from kfp.components import func_to_container_op, InputPath, OutputPath
#single component pipeline, base implementation
#this does not have input parameters as the current implementation
#has hardcoded query parameters. This will need to be changed
#when updating for multiple step pipeline.


@kfp.dsl.component
def full_LSTM_component():
    return kfp.dsl.ContainerOp(
        name='LSTM component',
        image='$HOME/infra/chromeperf/ml_experiments/ML/lstm/lstm_v1')


@dsl.pipeline(name='LSTM pipeline',
              description='LSTM anomaly detection pipeline')
def lstm_pipeline():
    single_step = full_LSTM_component()


if __name__ == '__main__':
    # Compiling the pipeline
    kfp.compiler.Compiler().compile(lstm_pipeline, __file__ + '.yaml')

client = kfp.Client()
lstm_experiment = client.create_experiment(name='demo')
lstm_run = client.run_pipeline(lstm_experiment.id, 'LSTM pipeline',
                               'lstm_pipeline.yaml')
