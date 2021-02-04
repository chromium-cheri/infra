FROM python:3.8

COPY requirements.txt ./
RUN pip3 install --no-cache-dir -r requirements.txt

COPY ./LSTM_v2.py ./

CMD [ "python", "./LSTM_v2.py" ]
