import subprocess

def CheckChangeOnUpload(input_api, output_api):
    results = []
    results += input_api.canned_checks.CheckDoNotSubmit(input_api, output_api)

    # Run WCT tests.
    process = subprocess.Popen(["xvfb-run", "-a",
            "./node_modules/web-component-tester/bin/wct"])
    process.communicate()
    if process.returncode != 0:
        results.append(output_api.PresubmitError(
            "Frontend tests failed with error code %d" % process.returncode))
    return results
