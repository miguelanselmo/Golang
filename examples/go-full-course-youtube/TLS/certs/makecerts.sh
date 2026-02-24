#!/bin/bash
# call this script with an email address (valid or not).
# like:
# ./makecert.sh joe@random.com
mkdir certs
rm certs/*
echo "make server cert"
openssl req -new -nodes -x509 -out server.pem -keyout server.key -days 3650 -subj "/C=PT/ST=LIS/L=LIS/O=Random Company/OU=IT/CN=www.random.com/emailAddress=$1"
echo "make client cert"
openssl req -new -nodes -x509 -out client.pem -keyout client.key -days 3650 -subj "/C=PT/ST=LIS/L=LIS/O=Random Company/OU=IT/CN=www.random.com/emailAddress=$1"
