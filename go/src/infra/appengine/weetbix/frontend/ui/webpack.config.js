module.exports = {
    entry: './src/index.ts',
    mode: 'development',
    module: {
        rules: [
            { test: /\.css$/, use: 'css-loader' },
            { test: /\.ts$/, use: 'ts-loader' },
        ],
    },
};
