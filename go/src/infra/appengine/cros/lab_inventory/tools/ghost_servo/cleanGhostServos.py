import subprocess

count = 0
with open("./ghostServos.csv", "r") as f:
  while True:
    l = f.readline()
    if l.strip() == "":
      break

    infos = l.split(",")
    if len(infos) != 5:
      print("invalid info: %s" % l)

    hostname = infos[0]
    serial = infos[3]
    try:
      output = subprocess.check_output(
          ['skylab', 'update-labstation', '-delete-servo-serial', serial, hostname])
    except subprocess.CalledProcessError as e:
      print("failure: " + str(e))
      break

    count += 1
    print("successfully remove %d ghost servos: %s %s" % (count, hostname, serial))
    #if count >= 6:
    #    break
