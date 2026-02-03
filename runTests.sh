#!/bin/bash 

# TEST 1
echo -e "\e[1;92mRunning test 1: \e[94mLondon Network Map \e[0m\e[3;34m- Route: waterloo -> st_pancras \e[0m\e[1;91m| Trains: 100 \e[0m"

lines=$(go run main.go data/waterloo-st_pancras.map waterloo st_pancras 100 \
  | tee /dev/tty \
  | wc -l)

((lines--)) # Minus the "Winner is:" line

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 2
echo -e "\e[1;92mRunning test 2: \e[0m\e[3;34mRoute: bond_square -> space_port \e[0m\e[1;91m| Trains: 4 \e[0m"

lines=$(go run main.go data/bond_square-space_port.map bond_square space_port 4 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 3
echo -e "\e[1;92mRunning test 3: \e[0m\e[3;34mRoute: jungle -> desert \e[0m\e[1;91m| Trains: 10 \e[0m"

lines=$(go run main.go data/jungle-desert.map jungle desert 10 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 4  // beginning - terminus yhteys ei toimi?
echo -e "\e[1;92mRunning test 4: \e[0m\e[3;34mRoute: beginning -> terminus \e[0m\e[1;91m| Trains: 20 \e[0m"

lines=$(go run main.go data/beginning-terminus.map beginning terminus 20 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 11)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 5
echo -e "\e[1;92mRunning test 5: \e[0m\e[3;34mRoute: two -> four \e[0m\e[1;91m| Trains: 4 \e[0m"

lines=$(go run main.go data/one-six.map two four 4 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 6
echo -e "\e[1;92mRunning test 6: \e[0m\e[3;34mRoute: beethoven -> part \e[0m\e[1;91m| Trains: 9 \e[0m"

lines=$(go run main.go data/beethoven-part.map beethoven part 9 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo


# TEST 7
echo -e "\e[1;92mRunning test 7: \e[0m\e[3;34mRoute: small -> large \e[0m\e[1;91m| Trains: 9 \e[0m"

lines=$(go run main.go data/small-large.map small large 9 \
  | tee /dev/tty \
  | wc -l)

((lines--))

echo -e "\e[1;33mTotal turns:\e[0m \e[1;91m$lines\e[0m (max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo
