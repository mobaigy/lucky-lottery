# /bin/bash
# wrk -t10 -c10 -d5 -s lottery.lua http://localhost:10080/lottery/v1/get_lucky
wrk -t0 -c1000 -d4=30s -T1s --script=lottery.lua --latency  "http://localhost:10080/lottery/v2/get_lucky"