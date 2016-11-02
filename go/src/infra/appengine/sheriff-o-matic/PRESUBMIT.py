import subprocess

def CheckChangeOnUpload(input_api, output_api):
    cmd = input_api.Command(
        name='xvfb-run',
        cmd=["xvfb-run", "-a",
                "./node_modules/web-component-tester/bin/wct"],
        kwargs={},
        message=output_api.PresubmitError)
    if input_api.verbose:
        print('Running xvfb-run')
    return input_api.RunTests([cmd])
