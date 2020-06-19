package redisclient

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/utils"
	"github.com/gomodule/redigo/redis"
)

type Redis struct {
	Pool           *redis.Pool
	IP             string
	Port           string
	Passwd         string
	Authentication bool
}

var (
	logger      *utils.Logger
	redisClient *Redis
	config      *common.Config
)

func NewRedis() *Redis {
	if redisClient == nil {
		redisClient = new(Redis)
	}

	return redisClient
}

func (r *Redis) Initialize() error {

	c, err := redis.Dial("tcp", r.IP+":"+r.Port)
	if err != nil {
		return fmt.Errorf("could not connect to redis server: %v", err)
	}
	defer c.Close()

	r.Pool = r.NewPool()

	logger.Info("Redis Client Initialization success!")

	return nil
}

func (r *Redis) NewPool() *redis.Pool {

	logger = utils.NewLogger()

	return &redis.Pool{
		// Maximum number of idle connections in the pool.
		MaxIdle:     1024,
		IdleTimeout: 240 * time.Second,
		// max number of connections
		MaxActive: 99999,
		// Dial is an application supplied function for creating and
		// configuring a connection.
		Dial: func() (redis.Conn, error) {
			c, err := redis.Dial("tcp", r.IP+":"+r.Port)
			if err != nil {
				panic(err.Error())
			}

			if r.Authentication {
				if err := r.Auth(c); err != nil {
					c.Close()
					return nil, err
				}
			}

			return c, err
		},
	}
}

func (r *Redis) ping() error {
	conn := r.Pool.Get()
	defer conn.Close()

	// Send PING command to Redis
	pong, err := conn.Do("PING")
	if err != nil {
		return err
	}

	// PING command returns a Redis "Simple String"
	// Use redisclient.String to convert the interface type to string
	s, err := redis.String(pong, err)
	if err != nil {
		return err
	}

	logger.Infof("PING Response = %s\n", s)
	// Output: PONG

	return nil
}

func (r *Redis) Auth(conn redis.Conn) error {

	_, err := conn.Do("AUTH", r.Passwd)
	if err != nil {
		return fmt.Errorf("redis auth error : %v", err)
	}

	return nil
}

func (r *Redis) Set(key string, val string) error {
	conn := r.Pool.Get()
	defer conn.Close()

	_, err := conn.Do("SET", key, val)
	if err != nil {
		return fmt.Errorf("redis error setting key %s to %s: %v", key, val, err)
	}

	return nil
}

func (r *Redis) SetByConn(conn redis.Conn, key string, val string) error {

	_, err := conn.Do("SET", key, val)
	if err != nil {
		return fmt.Errorf("redis error setting key %s to %s: %v", key, val, err)
	}

	return nil
}

func (r *Redis) GetConn() redis.Conn {
	conn := r.Pool.Get()
	return conn
}

func (r *Redis) Close(conn redis.Conn) {
	conn.Close()
}

func (r *Redis) Get(key string) (string, error) {

	conn := r.Pool.Get()
	defer conn.Close()

	s, err := redis.String(conn.Do("GET", key))
	if err != nil {
		return s, fmt.Errorf("redis error getting key %s: %v", key, err)
	}

	return s, nil
}

func (r *Redis) GetByConn(conn redis.Conn, key string) (string, error) {

	s, err := redis.String(conn.Do("GET", key))
	if err != nil {
		return s, fmt.Errorf("redis error getting key %s: %v", key, err)
	}

	return s, nil
}

func (r *Redis) Exists(key string) (bool, error) {

	conn := r.Pool.Get()
	defer conn.Close()

	ok, err := redis.Bool(conn.Do("EXISTS", key))
	if err != nil {
		return ok, fmt.Errorf("redis error checking if key %s exists: %v", key, err)
	}
	return ok, err
}

func (r *Redis) Delete(key string) error {

	conn := r.Pool.Get()
	defer conn.Close()

	_, err := conn.Do("DEL", key)
	return err
}

func (r *Redis) GetKeys(pattern string) ([]string, error) {

	conn := r.Pool.Get()
	defer conn.Close()

	iter := 0
	keys := []string{}
	for {
		arr, err := redis.Values(conn.Do("SCAN", iter, "MATCH", pattern))
		if err != nil {
			return keys, fmt.Errorf("redis error retrieving '%s' keys", pattern)
		}

		iter, _ = redis.Int(arr[0], nil)
		k, _ := redis.Strings(arr[1], nil)
		keys = append(keys, k...)

		if iter == 0 {
			break
		}
	}

	return keys, nil
}

func (r *Redis) Incr(counterKey string) (int, error) {

	conn := r.Pool.Get()
	defer conn.Close()

	return redis.Int(conn.Do("INCR", counterKey))
}

func (r *Redis) CleanupHook() {

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	signal.Notify(c, syscall.SIGTERM)
	signal.Notify(c, syscall.SIGKILL)
	go func() {
		<-c
		r.Pool.Close()
		logger.Info("Redis Pool Closed")
		os.Exit(0)
	}()
}
