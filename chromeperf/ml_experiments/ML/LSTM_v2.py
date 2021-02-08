from scipy import stats
from keras.layers import Input, Dropout, Dense, LSTM, TimeDistributed, RepeatVector
import seaborn as sns
import joblib
from keras import regularizers
from keras.models import Model
from google.cloud import bigquery
import matplotlib.pyplot as plt
from sklearn.preprocessing import MinMaxScaler
from tensorflow.keras import layers
from tensorflow import keras
import tensorflow as tf
import pandas as pd
import numpy as np
import os
from datetime import datetime

sns.set(color_codes=True)


# The approach: We approach the data using an unsupervised learning method,
# specifically LSTM neural network with Autoencoder architecture, that is
# implemented in Python using Keras. We decided to use LSTM (i.e., Long Short
# Term Memory model), an artificial recurrent neural network (RNN). This network
# is based on the basic structure of RNNs, which are designed to handle
# sequential data, where the output from the previous step  is fed as input to
# the current step. LSTM is an improved version of the vanilla RNN, and has
# three different “memory” gates: forget gate, input gate and output gate. The
# forget gate controls what information in the cell state to forget, given new
# information that entered from the input gate. Our data is a time series (with
# revision numbers acting as the timestamps) so LSTM is a good fit, thus, it was
# chosen as a promising approach.
#
# Neural Network Model (LSTM autoencoder): We will use an autoencoder neural
# network architecture for this anomaly detection model. The way this works is
# that the model takes the training data, compresses it to its core features and
# then learns how to reconstruct that same data. This way the model learns what
# is 'normal' data and makes assumptions on how it will reconstruct the newer
# data coming in that it hasn't trained on. When it encounters data that varies
# from the norm, it will have a higher level of reconstruction error, thus
# identifying possible anomalous points. <br></br>Below we define the
# autoencoder model. It is made up of 7 layers, including an input and an output
# layer. The first two layers conduct the compressed representation of the data;
# the encoder. The third layer, the repeat vector layer distributes this
# compressed vector across the time steps of the decoder.<br></br> When we
# instantiate the model, we use 'Adam' as the optimiser of the neural network and
# 'MAE' to calculate the loss function. Adam is a replacement optimisation for
# stochastic gradient descent which combines AdaGrad and RMSProp algorithms to
# create an algorithm that can handle sparse gradients on noisy problems. Mae
# (Mean absolute error) is a loss function used for regression models. It is the
# sum of absolute differences between the target and the predicted variables.
# This means taht it measures the average magnitude of the errors in a set of
# predictions without considering directions.
def autoencoder_model(X):
    inputs = Input(shape=(X.shape[1], X.shape[2]))
    L1 = LSTM(16,
              activation='relu',
              return_sequences=True,
              kernel_regularizer=regularizers.l2(0.00))(inputs)
    L2 = LSTM(4, activation='relu', return_sequences=False)(L1)
    L3 = RepeatVector(X.shape[1])(L2)
    L4 = LSTM(4, activation='relu', return_sequences=True)(L3)
    L5 = LSTM(16, activation='relu', return_sequences=True)(L4)
    output = TimeDistributed(Dense(X.shape[2]))(L5)
    model = Model(inputs=inputs, outputs=output)
    return model


#The data we will be working with is currently being stored in the
#chromeperf-datalab bigquery project.The raw data is structured in the following
#way: [revision:INTEGER]--> This is the unique revision number for the build,
#[value:FLOAT] -->This is generally the mean of sample_values,[std_error:FLOAT]
#--> Standard error for value, [timestamp:TIMESTAMP] --> This is the time the
# data was uploaded to the dashboard,[master:STRING] --> Project,[bot:STRING]
#--> Platform,[test: STRING] -->Measurement data with the added information
#about the platform and the project --> Project/platform/measurement,
#[properties:STRING] --> Properties of the test, [sample_values:FLOAT]-->An
#array of values from multiple iterations of the specific story,
#[measurement:STRING]--> The exact metric being measured. The structure of the
#measurement usually is:benchmark/metric/label/story.Metrics have several label
#groups and each of those labels have individual stories to test.

bigquery_client = bigquery.Client(project='chromeperf-datalab')
#can change this later to be arrays so we can loop through them
# for multiple different combinations of metric, bot and platform
case = "ChromiumPerf", "linux-perf", "system_health.common_desktop/timeToFirstPaint/%/%"

sql = """
SELECT SPLIT(measurement, '/')[SAFE_OFFSET(2)] label, revision, value, std_error,
 sample_values
FROM `chromeperf.chromeperf_dashboard_data.rows`
WHERE DATE(timestamp) >= DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY)
AND master = "{MASTER}"
AND bot = "{BOT}"
AND measurement LIKE "{METRIC}"
ORDER BY revision ASC 
"""


def fetch_sample_data(case):
    MASTER, BOT, METRIC = case
    return bigquery_client.query(
        sql.format(**locals())).result().to_dataframe()


df = fetch_sample_data(case)

# Data Preprocessing: Current approach involves making a nested dictionary where
# each label has a dictionary of revision numbers that have the collected sample
# values across every instance of that label in that revision. This wil be
# further refined to make use of pandas and dataframe reshaping.

label_stats = {}
for label in label_names:
    revisions_dictionary = label_group[label]
    revisions_list = list(revisions_dictionary.keys())
    stats_dictionary = {}
    for revision in revisions_list:

        values = np.concatenate(revisions_dictionary[revision], axis=0)
        median = np.median(values)
        average = np.average(values)
        std = np.std(values)
        mean = np.mean(values)
        minimum = min(values)
        maximum = max(values)
        delta = maximum - minimum
        IQR = stats.iqr(values, interpolation='midpoint')

        stats_dictionary[revision] = {
            'total': sum(values),
            'median': median,
            'average': average,
            'standard deviation': std,
            'mean': mean,
            'min': minimum,
            'max': maximum,
            'delta': delta,
            'IQR': IQR
        }
    label_stats[label] = stats_dictionary

# Model building and training: We will create a model for each label so we must
# loop through each label in the data prepared above.
for label in label_stats:
    stats = pd.DataFrame.from_dict(label_stats[label]).transpose()
    #training testing split
    rowcount = stats.shape[0]
    training = round(rowcount * 0.75)
    training_set = stats.iloc[0:training]  #is this an inclusive slice
    testing_set = stats.iloc[training:]

    #raw data plots
    #training data
    fig, ax = plt.subplots(figsize=(14, 6), dpi=80)
    ax.plot(training_set['median'],
            label='median',
            color='blue',
            animated=True,
            linewidth=1)
    ax.plot(training_set['min'],
            label='min',
            color='black',
            animated=True,
            linewidth=1)
    ax.plot(training_set['max'],
            label='max',
            color='red',
            animated=True,
            linewidth=1)
    ax.plot(training_set['delta'],
            label='delta',
            color='green',
            animated=True,
            linewidth=1)
    ax.plot(training_set['IQR'],
            label='IQR',
            color='magenta',
            animated=True,
            linewidth=1)
    plt.legend(loc='lower left')
    ax.set_title('Training data for ' + label, fontsize=14)
    plt.show()

    #testing data
    fig, ax = plt.subplots(figsize=(14, 6), dpi=80)
    ax.plot(testing_set['median'],
            label='median',
            color='blue',
            animated=True,
            linewidth=1)
    ax.plot(testing_set['min'],
            label='min',
            color='black',
            animated=True,
            linewidth=1)
    ax.plot(testing_set['max'],
            label='max',
            color='red',
            animated=True,
            linewidth=1)
    ax.plot(testing_set['delta'],
            label='delta',
            color='green',
            animated=True,
            linewidth=1)
    ax.plot(testing_set['IQR'],
            label='IQR',
            color='magenta',
            animated=True,
            linewidth=1)
    plt.legend(loc='lower left')
    ax.set_title('Testing data for ' + label, fontsize=14)
    plt.show()

    #fourier transform
    train_fft_set = np.fft.fft(training_set)
    test_fft_set = np.fft.fft(testing_set)

    fig, ax = plt.subplots(figsize=(14, 6), dpi=80)
    ax.plot(train_fft_set[:, 1].real,
            label='median',
            color='blue',
            animated=True,
            linewidth=1)
    ax.plot(train_fft_set[:, 5].real,
            label='min',
            color='black',
            animated=True,
            linewidth=1)
    ax.plot(train_fft_set[:, 6].real,
            label='max',
            color='red',
            animated=True,
            linewidth=1)
    ax.plot(train_fft_set[:, 7].real,
            label='delta',
            color='green',
            animated=True,
            linewidth=1)
    ax.plot(train_fft_set[:, 8].real,
            label='IQR',
            color='magenta',
            animated=True,
            linewidth=1)
    plt.legend(loc='lower left')
    ax.set_title('Training data for ' + label, fontsize=14)
    plt.show()

    fig, ax = plt.subplots(figsize=(14, 6), dpi=80)
    ax.plot(test_fft_set[:, 1].real,
            label='median',
            color='blue',
            animated=True,
            linewidth=1)
    ax.plot(test_fft_set[:, 5].real,
            label='min',
            color='black',
            animated=True,
            linewidth=1)
    ax.plot(test_fft_set[:, 6].real,
            label='max',
            color='red',
            animated=True,
            linewidth=1)
    ax.plot(test_fft_set[:, 7].real,
            label='delta',
            color='green',
            animated=True,
            linewidth=1)
    ax.plot(test_fft_set[:, 8].real,
            label='IQR',
            color='magenta',
            animated=True,
            linewidth=1)
    plt.legend(loc='lower left')
    ax.set_title('Test data for ' + label, fontsize=14)
    plt.show()

    # To complete the pre-processing of our data, we will first normalize it to
    # a range between 0 and 1. Then we reshape our data so that it is in a
    # suitable format to be input into an LSTM network. LSTM cells expect a 3
    # dimensional tensor of the form [data samples,time/revision steps,features].
    # Here, each sample input into the LSTM network represents one revision
    # (which acts as one step in time) and contains 5 features — the statistics
    # found for the collection of sample values at that revision.

    scaler = MinMaxScaler()
    X_train = scaler.fit_transform(training_set)
    X_test = scaler.transform(testing_set)
    scaler_filename = "scaler_data"
    joblib.dump(scaler, scaler_filename)

    X_train = X_train.reshape(X_train.shape[0], 1, X_train.shape[1])
    print("training data shape for " + label, X_train.shape)
    X_test = X_test.reshape(X_test.shape[0], 1, X_test.shape[1])
    print("test data shape for " + label, X_test.shape)

    model = autoencoder_model(X_train)
    model.compile(optimizer='adam', loss='mae')
    model.summary()

    # We run the model over 100 epochs. An epoch is one cycle through the full
    # training dataset. So in this scenario, we are running the model over the
    # training set 100 times in order to complete the training.

    nb_epochs = 100
    batch_size = 10
    history = model.fit(X_train,
                        X_train,
                        epochs=nb_epochs,
                        batch_size=batch_size,
                        validation_split=0.05).history

    # We plot the losses found in training to evaluate the performance of the
    # model we have built.

    fig, ax = plt.subplots(figsize=(14, 6), dpi=80)
    ax.plot(history['loss'], 'b', label='Train', linewidth=2)
    ax.plot(history['val_loss'], 'y', label='Validation', linewidth=2)
    ax.set_title('Model loss for ' + label, fontsize=14)
    ax.set_ylabel('Loss (mae)')
    ax.set_xlabel('Epoch')
    ax.legend(loc='upper right')
    plt.show()

    #loss distribution plot
    X_pred = model.predict(X_train)
    X_pred = X_pred.reshape(X_pred.shape[0], X_pred.shape[2])
    X_pred = pd.DataFrame(X_pred, columns=training_set.columns)
    X_pred.index = training_set.index

    scored = pd.DataFrame(index=training_set.index)
    Xtrain = X_train.reshape(X_train.shape[0], X_train.shape[2])
    scored['Loss_mae'] = np.mean(np.abs(X_pred - Xtrain), axis=1)
    plt.figure(figsize=(16, 9), dpi=80)
    plt.title('Loss Distribution for ' + label, fontsize=16)
    sns.distplot(scored['Loss_mae'], bins=20, kde=True, color='blue')
    plt.xlim([0.0, .5])

    sum_stats = scored['Loss_mae'].describe(percentiles=[.9, .95, .99])

    # The tutorial followed in this notebook suggests that the way to determine
    # the threshold is by analysing the loss distribution graph to determine
    # the point at which the loss is negligible. However, we have decided to
    # apply the 99th percentile as the threshold as it seems to provide a more
    # reliable marker for acceptance.

    X_pred = model.predict(X_test)
    X_pred = X_pred.reshape(X_pred.shape[0], X_pred.shape[2])
    X_pred = pd.DataFrame(X_pred, columns=testing_set.columns)
    X_pred.index = testing_set.index

    scored = pd.DataFrame(index=testing_set.index)
    Xtest = X_test.reshape(X_test.shape[0], X_test.shape[2])
    scored['Loss_mae'] = np.mean(np.abs(X_pred - Xtest), axis=1)
    scored['Threshold'] = sum_stats['99%']
    scored['Anomaly'] = scored['Loss_mae'] > scored['Threshold']

    scored.plot(logy=True,
                figsize=(16, 9),
                ylim=[1e-2, 1e2],
                color=['blue', 'yellow'])
    label_dict = label_stats[label]
    label_dict['model'] = model

    # datetime object containing current date and time
    now = datetime.now()
    # dd/mm/YY H:M:S
    dt_string = now.strftime("%d/%m/%Y %H:%M:%S")

    name = master + " " + bot + " " + measurement[:
                                                  -4] + " " + label + " " + dt_string + ".h5"
    model.save(name)
    print(name + " saved")
