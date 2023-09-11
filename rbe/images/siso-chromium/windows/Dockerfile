FROM mcr.microsoft.com/windows/servercore:ltsc2019
SHELL ["powershell.exe", "-ExecutionPolicy", "Bypass", "-Command", "$ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; $VerbosePreference = 'Continue';"]
RUN netsh interface ipv4 set subinterface \"vEthernet (Ethernet)\" mtu=1460 store=persistent

# Install Python 2.7.
ADD https://www.python.org/ftp/python/2.7.18/python-2.7.18.amd64.msi C:\\TEMP\\python.msi
RUN Start-Process msiexec.exe -ArgumentList \"/i C:\\TEMP\\python.msi /qn /norestart /log C:\\TEMP\\python_install_log.txt\" -wait

# Install Python 3.8.10
ADD https://www.python.org/ftp/python/3.8.10/python-3.8.10-amd64.exe c:\\TEMP\\python.exe
RUN Start-Process c:\\TEMP\\python.exe -Wait -ArgumentList @( \
  '/passive', \
  'InstallAllUsers=1' \
  )
RUN Rename-Item -Path 'c:\Program Files\Python38\python.exe' \
 -NewName 'c:\Program Files\Python38\python3.exe'

# update %PATH%
RUN $oldpath = (Get-ItemProperty -Path 'Registry::HKEY_LOCAL_MACHINE\System\CurrentControlSet\Control\Session Manager\Environment' -Name PATH).path; \
  $newpath = \"$oldpath;C:\Python27\;C:\Program Files\Python38\"; \
  Set-ItemProperty -Path 'Registry::HKEY_LOCAL_MACHINE\System\CurrentControlSet\Control\Session Manager\Environment' -Name PATH -Value $newPath

# Restore default shell for Windows containers.
SHELL ["cmd.exe", "/s", "/c"]