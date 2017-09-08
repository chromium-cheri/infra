
python_binary(
    name='daemon',
    entry_point='daemon.main:main',
    dependencies=[':src'],
    zip_safe=False
)


python_library(
    name='src',
    sources=rglobs('daemon/*.py'),
    dependencies=[
        '//3rdparty/python:pyyaml',
        '//3rdparty/python:httplib2',
        '//3rdparty/python:oauth2client',
        '//3rdparty/python:requests',
        '//3rdparty/python:py-lru-cache',
        # The below 3 packages are needed to fix an SSL error.
        '//3rdparty/python:pyOpenSSL',
        '//3rdparty/python:cryptography',
        '//3rdparty/python:idna',
        '//3rdparty/python:google-api-python-client',
    ],
    compatibility=['>=2.7', '<3']
)
