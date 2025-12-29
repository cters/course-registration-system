# ./test.sh reseed/build
if [ "$1" == "build" ]; then
  docker-compose build
fi
if [ "$1" == "reseed" ]; then
  docker-compose restart postgres-seed-data
else
  docker-compose up -d
fi

k6 run loadtesting/k6/test/courseRegistration.js -e BASE_URL=http://localhost:8081/v1/api -u 500 --insecure-skip-tls-verify 


# ./test.sh reseed/build
if [ "$1" == "build" ]; then
  docker-compose build
fi
if [ "$1" == "reseed" ]; then
  docker-compose restart postgres-seed-data
else
  docker-compose up -d
fi

k6 run loadtesting/k6/test/courseRegistration.js -e BASE_URL=http://localhost:8081/v1/api -u 500 --insecure-skip-tls-verify 