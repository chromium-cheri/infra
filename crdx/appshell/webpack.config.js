function getStyleUse(bundleFilename) {
  return [
    {
      loader: 'file-loader',
      options: {
        name: bundleFilename,
      },
    },
    { loader: 'extract-loader' },
    { loader: 'css-loader' },
    {
      loader: 'sass-loader',
      options: {
        includePaths: ['./node_modules'],
      }
    },
  ];
}

module.exports = [
  {
    entry: './app-shell.scss',
    output: {
      // This is necessary for webpack to compile, but we never reference this js file.
      filename: 'style-bundle-app-shell.js',
    },
    module: {
      rules: [{
        test: /app-shell.scss$/,
        use: getStyleUse('bundle-app-shell.css')
      }]
    },
  },
  {
    entry: "./src/components/app-shell.js",
    output: {
      filename: "bundle-app-shell.js"
    },
    devtool: 'source-map',
    devServer: {
      historyApiFallback: true 
    },
    module: {
      loaders: [{
        test: /.js$/,
        loader: 'babel-loader',
        query: {
          plugins:['transform-object-rest-spread'],
          presets: [['env',
          {
            // So we use es6 modules and babel doesn't screw up
            // classes that inherit from native elements.
            "targets": {
              "chrome": "72"
            }
          }
        ]]}
      }]
    },
  }
];
