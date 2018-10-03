const path = require('path');

module.exports = {
  entry: ['./src/firstts.ts', './src/index.ts', './src/member.ts', './src/shift.ts', './src/shiftscurrent.js', './src/shiftshistory.js', './src/shiftsgenerate.js'],
  devtool: 'inline-source-map',
  module: {
    rules: [
      {
        test: /\.tsx?$/,
        use: 'ts-loader',
        exclude: /node_modules/
      }
    ]
  },
  resolve: {
    extensions: [ '.tsx', '.ts', '.js' ]
  },
  output: {
    filename: 'bundle.js',
    path: path.resolve(__dirname, 'dist')
  }
};
