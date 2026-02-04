# Stations-Pathfinder

Pathfinding algorithm for finding most efficient paths to move trains from one destination to another.

## Requirements
- Pathfinder identifies the quickest way to move some number of trains from start station to end station.
- Pathfinder identifies the shortest routes from start to end station
- Pathfinder identifies and displays minimal number of train movements turns in standard output
- The program does not cause memory leaks 
- The program exits gracefully irrespective of the inputs

## Network map
Network map is a file containing locations of stations and the connections between those stations.

It contains the stations and the connections(tracks) between those stations.

The program works with massive network maps, identifies infinite loops in them and handles them accordingly. 

## Usage
- Basic usage
```
go run . [path to file containing network map] [start station] [end station] [number of trains]
```
_Map files for test cases are under data/ folder (see examples below)_

- Show program usage with help flag
```
go run . -help
```
_The -help flag must be the only given argument if used_

- Enable timer for the program by adding -timer as last argument
```
go run . [path to file containing network map] [start station] [end station] [number of trains] *-timer*
```

## Examples
- Run 2 trains from waterloo to st_pancras using waterloo-st_pancras.map
```
go run . data/waterloo-st_pancras.map waterloo st_pancras 2
```
```
T1-victoria T2-euston
T1-st_pancras T2-st_pancras
```

- Run 4 trains from bond_square to space_port using bond_square-space_port.map and enable info mode
```
go run . data/bond_square-space_port.map bond_square space_port 4 -info
```
```
T1-apple_avenue
T1-orange_junction T2-apple_avenue
T1-space_port T2-orange_junction T3-apple_avenue
T2-space_port T3-orange_junction T4-apple_avenue
T3-space_port T4-orange_junction
T4-space_port
*Runtime: 108.612µs*
```
_Output will be printed with different colors for trains_

- Run all test cases with one command
```
./runTests.sh
```
```
Running test 1: London Network Map - Route: waterloo -> st_pancras | Trains: 2 
. 
.
.
Running test 7: Route: small -> large | Trains: 9
```
_Runs all 7 test cases in a row and a bonus one_

### Stations
- The stations section starts with the word _stations:_
- Max size of network map is 10k stations

### Connections
- Each connection describes a track between two stations: <station A> - <station B>
- Trains can move in any direction between connected stations.
- Each track can be only used once per train movement turn.

## Movement
- The start and end station can have infinite trains, all other stations can have _only one_ train at a time
- A station must be empty _before_ another train can proceed along a track to that station.
- Each train can move only once / turn. Program will display the next location of each turn for every turn.
- Program creates appropriate number of trains and names them T1, T2, ..., Txxx etc.
- Every turn train movements will be displayed on a single line. Each line represents all train movement for that turn. Thus number of lines equals to number of train movement turns.
```
T1-victoria
T1-st_pancras T2-victoria
T2-st_pancras
```
__= 3 train movement turns__

## Testing
We've included the tasks test cases for maps in a shell script for easy testing.
Run the test with:
```
./runTests.sh
```
OR if running via windows git bash or the like try:
```
bash runTests.sh
```

## Error handling
- Incorrect number of command line arguments
- Start station does not exist
- End station does not exist
- Start and end station are the same
- No path between the start and end stations
- Duplicate connections, including those which are described in reverse
- Number of trains is not a valid positive integer
- Any coordinates which are not a valid positive integer
- Two stations exist at the exact same coordinate location
- Any connection with a stations which does not exist
- Duplicate station names
- Invalid station names

## Extras
- Visualization
  - Running the program generates a visualiza.html file which shows visually how the trains run from start to finish
- Shell script for easy map testing
- Enhanced error handling
  - More error descriptions in various different error cases
- Better than minimum expected performance
- Help flag
- Program runtimer
- Pretty colors in info mode
  - Use -info flag as last argument

