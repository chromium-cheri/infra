const path = require('path');

module.exports = {
  entry: {
    'elements/mr-app/mr-app': './elements/mr-app/mr-app.js',
    'elements/chdir/mr-profile-page/mr-profile-page': './elements/chdir/mr-profile-page/mr-profile-page.js',
  },
  devtool: 'inline-source-map',
  resolve: {
    extensions: ['.js'],
  },
  output: {
    filename: '[name].min.js',
    path: path.resolve(__dirname),
  },
};
