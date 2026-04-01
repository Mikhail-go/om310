# client program run ./om310 <workig time in hour> <output file>
# defaul 240 /dev/null
# connect to serv2om, use TCP port 4545
# read all OM-310 parametrs and save in file PL310config.txt
# use simple text command interface to modify individual OM-310 parametr, and switch on/off 2 internal relay ОМ-310
# polling  serv2om and pull data from him in <output file> and own influxdb2 database
