#!/bin/bash 

# Helper function to run test and count only valid move lines
run_test() {
    map=$1
    start=$2
    end=$3
    trains=$4
    

    lines=$(go run . "$map" "$start" "$end" "$trains" \
      | tee /dev/tty \
      | grep -c "^T")
    
    echo -e "\033[1;33mTotal turns:\033[0m \033[1;91m$lines\033[0m"
}

# TEST 1
echo -e "\033[1;92mRunning test 1: \033[94mLondon Network Map \033[0m\033[3;34m- Route: waterloo -> st_pancras \033[0m\033[1;91m| Trains: 2 \033[0m"
run_test "data/waterloo-st_pancras.map" "waterloo" "st_pancras" "2"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 2
echo -e "\033[1;92mRunning test 2: \033[0m\033[3;34mRoute: bond_square -> space_port \033[0m\033[1;91m| Trains: 4 \033[0m"
run_test "data/bond_square-space_port.map" "bond_square" "space_port" "4"
echo -e "(max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 3 (Jungle)
echo -e "\033[1;92mRunning test 3: \033[0m\033[3;34mRoute: jungle -> desert \033[0m\033[1;91m| Trains: 10 \033[0m"
run_test "data/jungle-desert.map" "jungle" "desert" "10"
echo -e "(max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 4
echo -e "\033[1;92mRunning test 4: \033[0m\033[3;34mRoute: beginning -> terminus \033[0m\033[1;91m| Trains: 20 \033[0m"
run_test "data/beginning-terminus.map" "beginning" "terminus" "20"
echo -e "(max: 11)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 5
echo -e "\033[1;92mRunning test 5: \033[0m\033[3;34mRoute: two -> four \033[0m\033[1;91m| Trains: 4 \033[0m"
run_test "data/one-six.map" "two" "four" "4"
echo -e "(max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 6
echo -e "\033[1;92mRunning test 6: \033[0m\033[3;34mRoute: beethoven -> part \033[0m\033[1;91m| Trains: 9 \033[0m"
run_test "data/beethoven-part.map" "beethoven" "part" "9"
echo -e "(max: 6)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 7
echo -e "\033[1;92mRunning test 7: \033[0m\033[3;34mRoute: small -> large \033[0m\033[1;91m| Trains: 9 \033[0m"
run_test "data/small-large.map" "small" "large" "9"
echo -e "(max: 8)"
echo
echo "------------------------------------------------------------------------------------------------"
echo

# TEST 8 (BONUS)
echo -e "\033[1;92mRunning Test 8 (BONUS): \033[0m\033[3;34mRoute: start -> end \033[0m\033[1;91m| Trains: 20 \033[0m"
run_test "data/ant_map.map" "start" "end" "20"
echo
echo "------------------------------------------------------------------------------------------------"
echo