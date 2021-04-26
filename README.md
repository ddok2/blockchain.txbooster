# BLOCKCHAIN.TXBOOSTER

TxBooster is a software component designed to improve the performance of a blockchain network, e.g. Hyperledger Fabric, in terms of transaction throughput.

The current version of TxBooster is compatible with Hyperledger Fabric v2.2.x

## Getting Started

### Prerequisites

- Go (1.14.0 or greater)
- Docker (17.06.2-ce or greater)
- Docker-compose (1.14.0 or greater)
- Hyperledger Fabric (2.2 or greater)

### Building TxBooster

TxBooster supports go module for dependency management. 
To build the executable, please simply execute `go build`.

```bash
$ GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build cmd/main.go
```


## Running TxBooster on Docker Swarm
### Docker build
```bash
$ docker build -t txbooster . --no-cache
```

### Docker Swarm Deploy
```bash
$ docker stack deploy ${DOCKER_SWARM_STACK} -c ${PATH_DOCKER_COMPOSE}

### example
$ docker stack deploy nuriflex -c docker-comopse.yaml
```

## Under the hood
### Configuring TxBooster

* ENV File

Make `.env` file in root.
```bash
$ cp .env.example .env # or touch .env
```
Change `crypto-config` path in `.env`
```bash
$ cat > .env
CRYPTOCONFIG_FIXTURE_PATH="Your path"
```


* Config File

The configuration file is placed at `configs/config.yaml`

```yaml
name: "nuri-txbooster-network"
version: 1.0.0
client:
  organization: NuriOrg
  logging:
    level: info
  cryptoconfig:
    path: ${CRYPTOCONFIG_FIXTURE_PATH}
  BCCSP:
    security:
     enabled: true
     default:
      provider: "SW"
     hashAlgorithm: "SHA2"
     softVerify: true
     level: 256
  tlsCerts:
    systemCertPool: false
    client:
      keyfile:
      certfile:
channels:
  exchange-channel:
    peers:
      peer0.nuriorg.exchange.com:
        endorsingPeer: true
        chaincodeQuery: true
        ledgerQuery: true
        eventSource: true
    policies:
      queryChannelConfig:
        minResponses: 1
        maxTargets: 1
        retryOpts:
          attempts: 5
          initialBackoff: 500ms
          maxBackoff: 5s
          backoffFactor: 2.0
organizations:
  NuriOrg:
    mspid: NuriOrgMSP
    cryptoPath: peerOrganizations/nuriorg.exchange.com/users/{userName}@nuriorg.exchange.com/msp
    peers:
      - peer0.nuriorg.exchange.com
    certificateAuthorities:
      - ca.nuriorg.exchange.com
orderers:
  orderer0.exchange.com:
    url: orderer0.exchange.com:7050
    grpcOptions:
      ssl-target-name-override: orderer0.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
  orderer1.exchange.com:
    url: orderer1.exchange.com:8050
    grpcOptions:
      ssl-target-name-override: orderer1.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
  orderer2.exchange.com:
    url: orderer2.exchange.com:9050
    grpcOptions:
      ssl-target-name-override: orderer2.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
  orderer3.exchange.com:
    url: orderer3.exchange.com:10050
    grpcOptions:
      ssl-target-name-override: orderer3.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
peers:
  peer0.nuriorg.exchange.com:
    url: peer0.nuriorg.exchange.com:7051
    eventUrl: peer0.nuriorg.exchange.com:7053
    grpcOptions:
      ssl-target-name-override: peer0.nuriorg.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/peerOrganizations/nuriorg.exchange.com/tlsca/tlsca.nuriorg.exchange.com-cert.pem
  peer1.nuriorg.exchange.com:
    url: peer1.nuriorg.exchange.com:8051
    eventUrl: peer1.nuriorg.exchange.com:8053
    grpcOptions:
      ssl-target-name-override: peer1.nuriorg.exchange.com
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      allow-insecure: false
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/peerOrganizations/nuriorg.exchange.com/tlsca/tlsca.nuriorg.exchange.com-cert.pem
certificateAuthorities:
  ca.nuriorg.exchange.com:
    url: http://localhost:17054
    httpOptions:
      verify: false
    registrar:
      enrollId: admin
      enrollSecret: adminpw
    caName: ca.nuriorg.exchange.com
    tlsCACerts:
      path: ${CRYPTOCONFIG_FIXTURE_PATH}/peerOrganizations/nuriorg.exchange.com/ca/ca.nuriorg.exchange.com-cert.pem

```

## Further Information
For further information please contact [syna@nuritelelcom.com](mailto:syna@nuritelecom.com)

