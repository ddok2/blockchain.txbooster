# BLOCKCHAIN.TXBOOSTER

TxBooster is a software component designed to improve the performance of a blockchain network, e.g. Hyperledger Fabric, in terms of transaction throughput.
The current version of TxBooster is compatible with Hyperledger Fabric v1.4.x

## Getting Started

### Prerequisites

- Go (1.13.0 or greater)
- Docker (17.06.2-ce or greater)
- Docker-compose (1.14.0 or greater)


### Building TxBooster

TxBooster supports go module for dependency management. 
To build the executable, please simply execute `go build`.

```
$ GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build cmd/main.go
```


## Running TxBooster
### Docker Build
```bash
$ docker build -t txbooster . --no-cache
```

### Docker-compose Up
```bash
$ docker-compose -f docker-compose.yaml up -d
```

## Under the hood
### Configuring TxBooster
The configuration file is placed at `configs/config.yaml`

```yaml
name: "heroes-service-network"
version: 1.0.0
client:

  # Which organization does this application instance belong to? The value must be the name of an org
  # defined under "organizations"
  organization: NuriOrg

  logging:
    level: info


  # Root of the MSP directories with keys and certs.
  cryptoconfig:
    path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config


  # BCCSP config for the client. Used by GO SDK.
  BCCSP:
    security:
     enabled: true
     default:
      provider: "SW"
     hashAlgorithm: "SHA2"
     softVerify: true
     level: 256

  tlsCerts:
    # [Optional]. Use system certificate pool when connecting to peers, orderers (for negotiating TLS) Default: false
    systemCertPool: false

    # [Optional]. Client key and cert for TLS handshake with peers and orderers
    client:
      keyfile:
      certfile:

#
# [Optional]. But most apps would have this section so that channel objects can be constructed
# based on the content below. If an app is creating channels, then it likely will not need this
# section.
#
channels:
  # name of the channel
  exchange-channel:
    # Required. list of orderers designated by the application to use for transactions on this
    # channel. This list can be a result of access control ("org1" can only access "ordererA"), or
    # operational decisions to share loads from applications among the orderers.  The values must
    # be "names" of orgs defined under "organizations/peers"
    # deprecated: not recommended, to override any orderer configuration items, entity matchers should be used.
    # orderers:
    #  - orderer.exchange.com

    # Required. list of peers from participating orgs
    peers:
      peer0.nuriorg.exchange.com:
        # [Optional]. will this peer be sent transaction proposals for endorsement? The peer must
        # have the chaincode installed. The app can also use this property to decide which peers
        # to send the chaincode install request. Default: true
        endorsingPeer: true

        # [Optional]. will this peer be sent query proposals? The peer must have the chaincode
        # installed. The app can also use this property to decide which peers to send the
        # chaincode install request. Default: true
        chaincodeQuery: true

        # [Optional]. will this peer be sent query proposals that do not require chaincodes, like
        # queryBlock(), queryTransaction(), etc. Default: true
        ledgerQuery: true

        # [Optional]. will this peer be the target of the SDK's listener registration? All peers can
        # produce events but the app typically only needs to connect to one to listen to events.
        # Default: true
        eventSource: true
      peer1.nuriorg.exchange.com:

    policies:
      #[Optional] options for retrieving channel configuration blocks
      queryChannelConfig:
        #[Optional] min number of success responses (from targets/peers)
        minResponses: 1
        #[Optional] channel config will be retrieved for these number of random targets
        maxTargets: 1
        #[Optional] retry options for query config block
        retryOpts:
          #[Optional] number of retry attempts
          attempts: 5
          #[Optional] the back off interval for the first retry attempt
          initialBackoff: 500ms
          #[Optional] the maximum back off interval for any retry attempt
          maxBackoff: 5s
          #[Optional] he factor by which the initial back off period is exponentially incremented
          backoffFactor: 2.0


#
# list of participating organizations in this network
#
organizations:
  NuriOrg:
    mspid: NuriOrgMSP
    cryptoPath: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/peerOrganizations/nuriorg.exchange.com/users/{userName}@nuriorg.exchange.com/msp
    peers:
      - peer0.nuriorg.exchange.com
      - peer1.nuriorg.exchange.com

    # [Optional]. Certificate Authorities issue certificates for identification purposes in a Fabric based
    # network. Typically certificates provisioning is done in a separate process outside of the
    # runtime network. Fabric-CA is a special certificate authority that provides a REST APIs for
    # dynamic certificate management (enroll, revoke, re-enroll). The following section is only for
    # Fabric-CA servers.
    certificateAuthorities:
      - ca.nuriorg.exchange.com

#
# List of orderers to send transaction and channel create/update requests to. For the time
# being only one orderer is needed. If more than one is defined, which one get used by the
# SDK is implementation specific. Consult each SDK's documentation for its handling of orderers.
#
orderers:
  orderer0.exchange.com:
    url: orderer0.exchange.com:7050

    # these are standard properties defined by the gRPC library
    # they will be passed in as-is to gRPC client constructor
    grpcOptions:
      ssl-target-name-override: orderer0.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem

  orderer1.exchange.com:
    url: orderer1.exchange.com:17050

    # these are standard properties defined by the gRPC library
    # they will be passed in as-is to gRPC client constructor
    grpcOptions:
      ssl-target-name-override: orderer1.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
  orderer2.exchange.com:
    url: orderer2.exchange.com:27050

    # these are standard properties defined by the gRPC library
    # they will be passed in as-is to gRPC client constructor
    grpcOptions:
      ssl-target-name-override: orderer2.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem
  orderer3.exchange.com:
    url: orderer3.exchange.com:37050

    # these are standard properties defined by the gRPC library
    # they will be passed in as-is to gRPC client constructor
    grpcOptions:
      ssl-target-name-override: orderer3.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/ordererOrganizations/exchange.com/tlsca/tlsca.exchange.com-cert.pem

# List of peers to send various requests to, including endorsement, query
# and event listener registration.
#
peers:
  peer0.nuriorg.exchange.com:
    # this URL is used to send endorsement and query requests
    url: peer0.nuriorg.exchange.com:7051
    # eventUrl is only needed when using eventhub (default is delivery service)
    eventUrl: peer0.nuriorg.exchange.com:7053

    grpcOptions:
      ssl-target-name-override: peer0.nuriorg.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/peerOrganizations/nuriorg.exchange.com/tlsca/tlsca.nuriorg.exchange.com-cert.pem

  peer1.nuriorg.exchange.com:
    # this URL is used to send endorsement and query requests
    url: peer1.nuriorg.exchange.com:8051
    # eventUrl is only needed when using eventhub (default is delivery service)
    eventUrl: peer1.nuriorg.exchange.com:8053

    grpcOptions:
      ssl-target-name-override: peer1.nuriorg.exchange.com
      # These parameters should be set in coordination with the keepalive policy on the server,
      # as incompatible settings can result in closing of connection.
      # When duration of the 'keep-alive-time' is set to 0 or less the keep alive client parameters are disabled
      keep-alive-time: 0s
      keep-alive-timeout: 20s
      keep-alive-permit: false
      fail-fast: false
      # allow-insecure will be taken into consideration if address has no protocol defined, if true then grpc or else grpcs
      allow-insecure: false

    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/peerOrganizations/nuriorg.exchange.com/tlsca/tlsca.nuriorg.exchange.com-cert.pem


#
# Fabric-CA is a special kind of Certificate Authority provided by Hyperledger Fabric which allows
# certificate management to be done via REST APIs. Application may choose to use a standard
# Certificate Authority instead of Fabric-CA, in which case this section would not be specified.
#
certificateAuthorities:
  ca.nuriorg.exchange.com:
    url: http://localhost:17054
    # Fabric-CA supports dynamic user enrollment via REST APIs. A "root" user, a.k.a registrar, is
    # needed to enroll and invoke new users.
    httpOptions:
      verify: false
    registrar:
      enrollId: admin
      enrollSecret: adminpw
    # [Optional] The optional name of the CA.
    caName: ca.nuriorg.exchange.com
    tlsCACerts:
      # Certificate location absolute path
      path: /Users/sung/Development/10.nuritelecom/hf-production/exchange-bc-production/crypto-config/peerOrganizations/nuriorg.exchange.com/ca/ca.nuriorg.exchange.com-cert.pem

entityMatchers:
  peer:
    - pattern: (\w*)peer0.nuriorg.exchange.com(\w*)
      urlSubstitutionExp: peer0.nuriorg.exchange.com:7051
      eventUrlSubstitutionExp: peer0.nuriorg.exchange.com:7053
      sslTargetOverrideUrlSubstitutionExp: peer0.nuriorg.exchange.com
      mappedHost: peer0.nuriorg.exchange.com

    - pattern: (\w*)peer1.nuriorg.exchange.com(\w*)
      urlSubstitutionExp: peer1.nuriorg.exchange.com:8051
      eventUrlSubstitutionExp: peer1.nuriorg.exchange.com:8053
      sslTargetOverrideUrlSubstitutionExp: peer1.nuriorg.exchange.com
      mappedHost: peer1.nuriorg.exchange.com

    - pattern: (\w*)peer0.nflexorg.exchange.com(\w*)
      urlSubstitutionExp: peer0.nflexorg.exchange.com:9051
      eventUrlSubstitutionExp: peer0.nflexorg.exchange.com:9053
      sslTargetOverrideUrlSubstitutionExp: peer0.nflexorg.exchange.com
      mappedHost: peer0.nflexorg.exchange.com

    - pattern: (\w*)peer1.nflexorg.exchange.com(\w*)
      urlSubstitutionExp: peer1.nflexorg.exchange.com:10051
      eventUrlSubstitutionExp: peer1.nflexorg.exchange.com:10053
      sslTargetOverrideUrlSubstitutionExp: peer1.nflexorg.exchange.com
      mappedHost: peer1.nflexorg.exchange.com
#    - pattern: (\w*)peer1.org1.hf.chainhero.io(\w*)
#      urlSubstitutionExp: localhost:8051
#      eventUrlSubstitutionExp: localhost:8053
#      sslTargetOverrideUrlSubstitutionExp: peer1.org1.hf.chainhero.io
#      mappedHost: peer1.org1.hf.chainhero.io

  orderer:
    - pattern: (\w*)orderer0.exchange.com(\w*)
      urlSubstitutionExp: orderer0.exchange.com:7050
      sslTargetOverrideUrlSubstitutionExp: orderer0.exchange.com
      mappedHost: orderer0.exchange.com

    - pattern: (\w*)orderer1.exchange.com(\w*)
      urlSubstitutionExp: orderer1.exchange.com:17050
      sslTargetOverrideUrlSubstitutionExp: orderer1.exchange.com
      mappedHost: orderer1.exchange.com

    - pattern: (\w*)orderer2.exchange.com(\w*)
      urlSubstitutionExp: orderer2.exchange.com:27050
      sslTargetOverrideUrlSubstitutionExp: orderer2.exchange.com
      mappedHost: orderer2.exchange.com

    - pattern: (\w*)orderer3.exchange.com(\w*)
      urlSubstitutionExp: orderer3.exchange.com:37050
      sslTargetOverrideUrlSubstitutionExp: orderer3.exchange.com
      mappedHost: orderer3.exchange.com



  certificateAuthorities:
    - pattern: (\w*)ca.nuriorg.exchange.com(\w*)
      urlSubstitutionExp: http://localhost:17054
      mappedHost: ca.nuriorg.exchange.com

```

## Further Information
For further information please contact [syna@nuritelelcom.com](mailto:syna@nuritelecom.com)

