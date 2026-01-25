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
```
go run . [path to file containing network map] [start station] [end station] [number of trains]
```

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
- Shell script for easy map testing
- Enhanced error handling
  - More error descriptions in various different error cases
- Better than minimum expected performance
- Other bonuses, flags, separate builds (own versions of the algorithm?)

