#!/bin/bash 

# TEST 1
echo -e "\033[1;92mRunning test 1: \033[94mLondon Network Map \033[0m\033[3;34m- Route: waterloo -> st_pancras \033[0m\033[1;91m| Trains: 2 \033[0m"

lines=$(go run . data/waterloo-st_pancras.map waterloo st_pancras 2 \
  | tee /dev/tty \
  | wc -l)

((lines--)) # Minus the "Winner is:" line

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 2
echo -e "\033[1;92mRunning test 2: \033[0m\033[3;34mRoute: bond_square -> space_port \033[0m\033[1;91m| Trains: 4 \033[0m"

lines=$(go run . data/bond_square-space_port.map bond_square space_port 4 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 3
echo -e "\033[1;92mRunning test 3: \033[0m\033[3;34mRoute: jungle -> desert \033[0m\033[1;91m| Trains: 10 \033[0m"

lines=$(go run . data/jungle-desert.map jungle desert 10 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 4
echo -e "\033[1;92mRunning test 4: \033[0m\033[3;34mRoute: beginning -> terminus \033[0m\033[1;91m| Trains: 20 \033[0m"

lines=$(go run . data/beginning-terminus.map beginning terminus 20 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 11)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 5
echo -e "\033[1;92mRunning test 5: \033[0m\033[3;34mRoute: two -> four \033[0m\033[1;91m| Trains: 4 \033[0m"

lines=$(go run . data/one-six.map two four 4 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 6
echo -e "\033[1;92mRunning test 6: \033[0m\033[3;34mRoute: beethoven -> part \033[0m\033[1;91m| Trains: 9 \033[0m"

lines=$(go run . data/beethoven-part.map beethoven part 9 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 7
echo -e "\033[1;92mRunning test 7: \033[0m\033[3;34mRoute: small -> large \033[0m\033[1;91m| Trains: 9 \033[0m"

lines=$(go run . data/small-large.map small large 9 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m (max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo