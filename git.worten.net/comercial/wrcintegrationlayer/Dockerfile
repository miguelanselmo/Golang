FROM alpine:3.15

RUN apk add --update --no-cache 
RUN apk add unzip
RUN apk add libaio
RUN apk add libnsl 
RUN apk add libc6-compat
RUN ln -s /lib64/* /lib

COPY /misc/oracle_driver /opt/oracle 
RUN unzip /opt/oracle/instantclient-basic-linux.x64-21.5.0.0.0dbru.zip -d /opt/oracle 
RUN rm -rf /opt/oracle/instantclient-basic-linux.x64-21.5.0.0.0dbru.zip

RUN cd /opt/oracle/instantclient_21_5
RUN ln -s /usr/lib/libnsl.so.2 /usr/lib/libnsl.so.1
RUN ln -s /lib/libc.so.6 /usr/lib/libresolv.so.2  

#RUN mkdir /etc/ld.so.conf.d/
#RUN sh -c "echo /opt/oracle/instantclient_21_5 > /etc/ld.so.conf.d/oracle-instantclient.conf"
#RUN ldconfig

ENV PATH=/opt/oracle/instantclient_21_5:$PATH
ENV PATH=/opt/oracle/instantclient_21_5/client64/bin:$PATH
RUN echo "$PATH"

ENV LD_LIBRARY_PATH=/opt/oracle/instantclient_21_5:$LD_LIBRARY_PATH
ENV LD_LIBRARY_PATH=/opt/oracle/instantclient_21_5/lib64:$LD_LIBRARY_PATH
RUN echo "$LD_LIBRARY_PATH"

ENV ORACLE_BASE=/opt/oracle/instantclient_21_5
RUN echo "$ORACLE_BASE"

ENV TNS_ADMIN=/opt/oracle/instantclient_21_5
RUN echo "$TNS_ADMIN"

ENV ORACLE_HOME=/opt/oracle/instantclient_21_5
RUN echo "$ORACLE_HOME"

COPY build /app
WORKDIR /app
ENTRYPOINT [ "/app/helloworld" ]