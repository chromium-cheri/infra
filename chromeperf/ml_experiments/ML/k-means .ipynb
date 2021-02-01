{
 "cells": [
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "<H4>Installations and imports</H4>"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {
    "jupyter": {
     "source_hidden": true
    }
   },
   "outputs": [],
   "source": [
    "!pip3 install --upgrade 'google-cloud-bigquery[pandas]' --user\n",
    "!pip3 install --upgrade pip --user\n",
    "!pip3 install scikit-learn\n",
    "!pip3 install google-cloud-bigquery-storage\n",
    "!pip3 install matplotlib\n",
    "!pip3 install kneed\n",
    "%load_ext google.cloud.bigquery\n",
    "\n",
    "\n",
    "import os\n",
    "import numpy\n",
    "import pandas as pd\n",
    "from google.cloud import bigquery\n",
    "import matplotlib.pyplot as plt\n",
    "from kneed import KneeLocator\n",
    "from sklearn.datasets import make_blobs\n",
    "from sklearn.cluster import KMeans\n",
    "from sklearn.metrics import silhouette_score\n",
    "from sklearn.preprocessing import StandardScaler\n",
    "from sklearn import preprocessing\n",
    "\n"
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "<H2>The approach</H2>\n",
    "We approach the data with the aim of understanding the underlying distribution of the sample values for each label within a metric. To do so, we wish to understand where natural clusters form within the data in order to identify potential shifts in the distribution of data over time. We decided to employ the use of k-means clustering because\n",
    "<ol>\n",
    "<li>It is relatively straightforward to implement</li>\n",
    "<li>It scales well with large datasets</li>\n",
    "<li>It can deal with clusters of varying shapes and sizes</li>\n",
    "<li>Provides clear visual indicators of movement</li>\n",
    "</ol>\n"
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "<H3> K-means Clustering </H3>\n",
    "The K-means clustering approach takes unlabelled data and splits it into a set number of (k) clusters. For each label dataset we will find the optimal number of clusters by using the elbow and silhoutte methods. \n",
    "<H4> Elbow method </H4>\n",
    "This is a heuristic used in determining the number of clusters in a data set. The method consists of plotting the explained variation as a function of the number of clusters, and picking the elbow of the curve as the number of clusters to use. The elbow is the cutoff point of the curve after which any increase in clusters doesn't make a significant impact. The idea is that the first few clusters provide the bulk of the information (explain a lot of variation), since the data naturally forms these set groups (so these clusters are necessary), but once the number of clusters exceeds the natural groupings, the added information will drop sharply, because it is just subdividing the actual groups. At this point there will appear a sharp elbow in the graph and this point returns the optimal k value for our k-means clustering.\n",
    "\n",
    "\n",
    "\n",
    "<H4> Silhoutte method </H4>\n",
    "We use the Silhoutte score to find out the quality of clustering for a set of data. It is used to measure how dense and well-separated the clusters are.\n",
    "The value of the Silhouette score varies from -1 to 1. 1 indicates dense clustering with well separated clusters. 0 indicates overlapping clusters with unclear cluster distinction and samples very close to the decision boundary of the neighboring clusters. A negative score suggests the data may have been assigned to incorrect clusters. \n",
    "\n",
    "For this notebook, we find the silhoutte score for a range of differnt k values. Our aim is to find which k value (number of clusters) results in the highest silhoutte score. This then becomes the k value that we use in the k-means clustering.\n",
    "\n",
    "Literature claims the silhoutte method to be more reliable than the Elbow method so we rely on the value from the silhoutte method to inform our k value decision.\n",
    "\n",
    "\n",
    "<H3> Sliding windows </H3>\n",
    "To increase our sample size and reduce the effects of noise at an individual revision, we create sliding windows. A window spans 50 revisions. We agregate all the sample values within each window. \n",
    "Then we can track how the centroid of each cluster shifts over multiple revision windows.\n"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {},
   "outputs": [],
   "source": [
    "bigquery_client = bigquery.Client(project='chromeperf-datalab')"
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "The data we will be working with is currently being stored in the chromeperf-datalab bigquery project. </br>\n",
    "The raw data is structured in the following way \n",
    "-revision\tINTEGER\t --> This is the unique revision number for the build\t\n",
    "- value\tFLOAT\t --> This is generally the mean of sample_values\t\n",
    "- std_error\tFLOAT\t --> Standard error for value\t\n",
    "- timestamp\tTIMESTAMP\t --> This is the time the data was uploaded to the dashboard\t\n",
    "- master\tSTRING --> Project\t\n",
    "- bot\tSTRING --> Platform\t\n",
    "- test\tSTRING -->Measurement data with the added information about the ---- platform and the project --> Project/platform/measurement\t\n",
    "- properties\tSTRING --> Properties of the test\t \n",
    "- sample_values\tFLOAT -->An array of values from multiple iterations of the specific story.\t\n",
    "- measurement\tSTRING\t --> The exact metric being measured. The structure of the measurement usually is:\n",
    "</br>benchmark/metric/label/story\t\n",
    "metrics have several label groups and each of those labels have individual stories to test.\t"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {},
   "outputs": [],
   "source": [
    "Query = \"\"\"\n",
    "SELECT SPLIT(measurement, '/')[SAFE_OFFSET(2)] label, revision, value, std_error, sample_values\n",
    "FROM `chromeperf.chromeperf_dashboard_data.rows`\n",
    "WHERE DATE(timestamp) >= DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY)\n",
    "AND master=\"ChromiumPerf\"\n",
    "AND bot=\"linux-perf\"\n",
    "AND measurement LIKE \"system_health.common_desktop/timeToFirstPaint/%/%\"\n",
    "ORDER BY revision ASC \n",
    "\"\"\""
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "The query determines the data that we will be pulling from bigquery. For this POC we will be analysing the timeToFirstPaint metric over the last 30 days. We have pulled out labels from the measurement field."
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {},
   "outputs": [],
   "source": [
    "query_job = bigquery_client.query(Query)\n",
    "df = query_job.to_dataframe()\n",
    "df.head(n=7)"
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "<H2> Data Preprocessing </H2>"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {
    "jupyter": {
     "source_hidden": true
    }
   },
   "outputs": [],
   "source": [
    "label_dictionary = {}\n",
    "\n",
    "\n",
    "for row in df.itertuples():\n",
    "\n",
    "    if row.label in label_dictionary: \n",
    "        label = label_dictionary[row.label]\n",
    "        if row.revision in label:\n",
    "            \n",
    "            label_revision = label[row.revision]\n",
    "           \n",
    "            label[row.revision]= numpy.append(label_revision,row.sample_values)\n",
    "        else:\n",
    "            label[row.revision] = row.sample_values\n",
    "\n",
    "    else:\n",
    "        label_dictionary[row.label] = {}\n",
    "        label_dictionary[row.label][row.revision] = row.sample_values\n",
    "        \n",
    "label_dictionary"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {},
   "outputs": [],
   "source": [
    "#get an array of the keys in the dictionary\n",
    "centroid_dictionary = {}\n",
    "\n",
    "\"\"\"\n",
    "This will create a dictionary of centroid clusters for each \n",
    "label for the current metric\n",
    "\"\"\"\n",
    "for label in label_dictionary.keys():\n",
    "\n",
    "    centroid_x = []\n",
    "    centroid_y = []\n",
    "    # for label in label_dictionary.keys(): \n",
    "    revisions_dictionary = label_dictionary[label]\n",
    "    revisions = list(revisions_dictionary.keys())\n",
    "    window_size = 50\n",
    "    window_number = 0\n",
    "    i=0\n",
    "    window_dictionary = {}\n",
    "    \n",
    "    #Finding the k-means clustering over each window of size 50 revsions\n",
    "    while i in range(0,len(revisions)-(window_size+1)):\n",
    "        selection = revisions[i:i+window_size]\n",
    "        frames = []\n",
    "        \n",
    "        #data preprocessing > ** REVIEW THIS, MAY NOT NEED THIS\n",
    "        for revision_label in selection:\n",
    "\n",
    "            dataframe = pd.DataFrame(revisions_dictionary[revision_label],columns = ['Value'])\n",
    "            dataframe.insert(0, 'Revision', revision_label)\n",
    "\n",
    "            frames.append(dataframe)\n",
    "        result = pd.concat(frames)\n",
    "        numpy_result = result.to_numpy()\n",
    "\n",
    "        scaler = StandardScaler()\n",
    "        scaled_features = scaler.fit_transform([ (y, y) for _,y in numpy_result ])\n",
    "\n",
    "        kmeans = KMeans(\n",
    "        init=\"random\",\n",
    "        n_clusters=3,\n",
    "        n_init=10,\n",
    "        max_iter=300,\n",
    "        random_state=42\n",
    "                        )\n",
    "        kmeans.fit(scaled_features)\n",
    "\n",
    "        kmeans_kwargs = {\n",
    "            \"init\": \"random\",\n",
    "            \"n_init\": 10,\n",
    "            \"max_iter\": 300,\n",
    "            \"random_state\": 42,\n",
    "        }\n",
    "\n",
    "        # A list holds the SSE values for each k\n",
    "        sse = []\n",
    "        \n",
    "        \"\"\"\n",
    "        ELBOW METHOD\n",
    "        \"\"\" \n",
    "        for k in range(1, 11): #Testing the different k values \n",
    "            kmeans = KMeans(n_clusters=k, **kmeans_kwargs)\n",
    "            kmeans.fit(scaled_features)\n",
    "            sse.append(kmeans.inertia_)\n",
    "        \n",
    "        #TODO: insert action item here for k value from elbow so we can do a comparison\n",
    "            \n",
    "        \"\"\"\n",
    "        SILHOUTTE METHOD\n",
    "        \"\"\"\n",
    "        # A list holds the silhouette coefficients for each k\n",
    "        silhouette_coefficients = []\n",
    "        \n",
    "        # We start at 2 clusters for silhouette coefficient\n",
    "        for k in range(2, 11):\n",
    "            kmeans = KMeans(n_clusters=k, **kmeans_kwargs)\n",
    "            kmeans.fit(scaled_features)\n",
    "            score = silhouette_score(scaled_features, kmeans.labels_)\n",
    "            silhouette_coefficients.append(score)\n",
    "\n",
    "        #from the silhoutte method we get the k_value\n",
    "        k_value = numpy.argmax(silhouette_coefficients)+2\n",
    "\n",
    "        kmeans_optimised = KMeans(n_clusters = k_value).fit(numpy_result)\n",
    "        centers = numpy.array(kmeans_optimised.cluster_centers_)\n",
    "        x, y = zip(*centers)\n",
    "        centroid_x = centroid_x + ([window_number]*k_value)\n",
    "        centroid_y = centroid_y + list(y)\n",
    "\n",
    "        window_dictionary[window_number] = list(y)\n",
    "        i+= (window_size-10) \n",
    "        window_number +=1\n",
    "    centroid_dictionary[label] = window_dictionary\n"
   ]
  },
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "<H2> Centroid plots for each label </H2>"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": null,
   "metadata": {},
   "outputs": [],
   "source": [
    "for key in centroid_dictionary:\n",
    "    \n",
    "    label_dict = centroid_dictionary[key].copy()\n",
    "    x_axis = []\n",
    "    y_axis = []\n",
    "  \n",
    "    for window in label_dict:\n",
    "        values = label_dict[window]\n",
    "        window_array = [window]*len(values)\n",
    "       \n",
    "        if len(x_axis)==0:\n",
    "            x_axis = window_array\n",
    "            y_axis = values\n",
    "        else:\n",
    "            x_axis = x_axis + window_array\n",
    "            y_axis = y_axis + values\n",
    "\n",
    "    plt.figure()\n",
    "    plt.scatter(x_axis,y_axis,color='black')\n",
    "    plt.title(key)\n",
    "    plt.show()"
   ]
  }
 ],
 "metadata": {
  "kernelspec": {
   "display_name": "Python 3",
   "language": "python",
   "name": "python3"
  },
  "language_info": {
   "codemirror_mode": {
    "name": "ipython",
    "version": 3
   },
   "file_extension": ".py",
   "mimetype": "text/x-python",
   "name": "python",
   "nbconvert_exporter": "python",
   "pygments_lexer": "ipython3",
   "version": "3.8.2"
  }
 },
 "nbformat": 4,
 "nbformat_minor": 4
}
