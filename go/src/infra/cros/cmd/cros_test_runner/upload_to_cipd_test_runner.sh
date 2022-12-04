#!/bin/bash
set -eu

# User defined vars
root_dir="/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cros/cmd/" # Ex: "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cmd/"
bin_dir="/usr/local/google/home/azrahman/chromiumos/infra/infra/go/bin/" # Ex: "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/bin/"
pkgs_dir="/usr/local/google/home/azrahman/chromiumos/infra/infra/build/packages" # Ex: "/usr/local/google/home/azrahman/chromiumos/infra/infra/build/packages"
ref_name="$USER-test" # Update this to whatever reference name you would like to set
# ref_name="dbeckett-test" # Update this to whatever reference name you would like to set

# System generated vars
ctr_pkg="cros_test_runner"
ctr_dir="$root_dir/$ctr_pkg"

build_and_copy_bin() {
 # Expects args (1)root_dir, (2)bin_dir, (3)pkg_name 
 echo " ----- building $3..."
 echo "building binary..."
 cd $1
 go build

 echo "Changing permission..."
 sudo chmod a+rwx $3

 echo "Copy binary..."
 sudo cp $3 $2
}

upload_and_set_ref() {
 # Expects args (1)pkgs_dir, (2)pkg_name, (3)ref_name 
 echo " ----- Uploading $2..."
 echo "Changing dir..."
 cd $1

 echo "Create CIPD package..."
 cipd create -pkg-def $2.yaml -pkg-var exe_suffix: -verbose

 echo " "
 echo "Read version:"
 read -r -p "Enter version: " ver

 echo "Set tag..."
 cipd set-ref chromiumos/infra/$2/linux-amd64 -ref=$3 -version=$ver
}

# Main code
# Build ctr
build_and_copy_bin $ctr_dir $bin_dir $ctr_pkg
# Upload binary and set ref
upload_and_set_ref $pkgs_dir $ctr_pkg $ref_name