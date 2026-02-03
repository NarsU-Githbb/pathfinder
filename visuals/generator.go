package visualization

import (
	"fmt"
	"math"
	"os"
	"pathfinder/network"
	"pathfinder/simulation"
	"sort"
	"strings"
	"text/template"
)

// INFO holds all data required for the html template
type VisData struct {
	Stations    []DisplayStation
	Connections []DisplayConnection
	Trains      []TrainAnim
	TotalTime   string
	ViewBox     string
}

// INFO represents a station node for rendering
type DisplayStation struct {
	Name       string
	X, Y       float64
	IsMajor    bool
	IsUsed     bool
	TypeClass  string
	LabelClass string
}

// INFO represents a track segment between stations
type DisplayConnection struct {
	Path   string
	IsUsed bool
}

// INFO contains animation data for a single train
type TrainAnim struct {
	ID        int
	Color     string
	Keyframes string
	Origin    string
	Dest      string
	Route     []RouteStop
}

// INFO represents a single stop in the trains schedule list
type RouteStop struct {
	Name      string
	AnimName  string
	Keyframes string
}

// INFO helper struct for coordinate calculations
type Point struct {
	X, Y float64
	Name string
}

// INFO calculates the intermediate corner point for orthogonal routing
// INFO ensures that lines between two points always break at the same angle
func getConsistentCorner(p1, p2 [2]float64, n1, n2 string) [2]float64 {
	var source, target [2]float64

	// INFO sort stations alphabetically to ensure deterministic direction
	// INFO this prevents trains from ghosting through walls on return trips
	if n1 < n2 {
		source, target = p1, p2
	} else {
		source, target = p2, p1
	}

	// INFO calculate distances on both axes
	dx := math.Abs(target[0] - source[0])
	dy := math.Abs(target[1] - source[1])

	var corner [2]float64
	// INFO determine major axis to decide which direction to move first
	if dx > dy {
		// INFO horizontal movement first if x distance is larger
		corner = [2]float64{target[0], source[1]}
	} else {
		// INFO vertical movement first if y distance is larger
		corner = [2]float64{source[0], target[1]}
	}

	return corner
}

// INFO generates the final html file with svg visualization
func GenerateStaticHTML(net *network.Network, turns [][]simulation.Move, startNode string, filename string) error {
	// INFO initialize max train id tracker
	maxTrainID := 0
	// INFO set to track end stations for special styling
	endNodes := make(map[string]bool)

	// INFO iterate all turns to find the highest train id used
	for _, t := range turns {
		for _, m := range t {
			if m.TrainID > maxTrainID {
				maxTrainID = m.TrainID
			}
		}
	}

	// INFO map to track current location of each train
	trainPos := make(map[int]string)
	// INFO initialize all trains at start node
	for i := 1; i <= maxTrainID; i++ {
		trainPos[i] = startNode
	}

	// INFO stores the full movement history for animation generation
	history := make(map[int][]string)
	// INFO sets to track which parts of the map are actually visited
	drawnStations := make(map[string]bool)
	drawnEdges := make(map[string]bool)

	// INFO mark start node as visited immediately
	drawnStations[startNode] = true
	// INFO record initial position in history
	for i := 1; i <= maxTrainID; i++ {
		history[i] = append(history[i], startNode)
	}

	// INFO process every turn in the simulation
	for _, turnMoves := range turns {
		// INFO process every move within the current turn
		for _, move := range turnMoves {
			prev := trainPos[move.TrainID]
			curr := move.Station
			// INFO if train moved to a new station
			if prev != curr {
				// INFO create sorted key for edge to ensure uniqueness
				names := []string{prev, curr}
				sort.Strings(names)
				edgeKey := names[0] + "||" + names[1]

				// INFO mark edge and stations as used
				drawnEdges[edgeKey] = true
				drawnStations[curr] = true
				drawnStations[prev] = true

				// INFO update train position
				trainPos[move.TrainID] = curr
			}
		}
		// INFO snapshot positions of all trains for this turn
		for i := 1; i <= maxTrainID; i++ {
			history[i] = append(history[i], trainPos[i])
		}
	}

	// INFO mark final positions as end nodes
	for i := 1; i <= maxTrainID; i++ {
		endNodes[trainPos[i]] = true
	}

	// INFO initialize bounds for coordinate projection
	minX, maxX := math.MaxFloat64, -math.MaxFloat64
	minY, maxY := math.MaxFloat64, -math.MaxFloat64

	// INFO calculate min and max coordinates from all stations
	for _, s := range net.Stations {
		fx, fy := float64(s.X), float64(s.Y)
		if fx < minX {
			minX = fx
		}
		if fx > maxX {
			maxX = fx
		}
		if fy < minY {
			minY = fy
		}
		if fy > maxY {
			maxY = fy
		}
	}

	// INFO prevent division by zero if map is a single point
	if minX == maxX {
		maxX += 10
	}
	if minY == maxY {
		maxY += 10
	}

	// INFO calculate dimensions for scaling
	dataW := maxX - minX
	dataH := maxY - minY
	maxDim := math.Max(dataW, dataH)

	// INFO scale map to a standardized 2000 unit size
	scale := 2000.0 / math.Max(maxDim, 1.0)

	var points []*Point
	// INFO map to store projected points by name
	ptMap := make(map[string]*Point)

	// INFO project all station coordinates to the new scale
	for name, s := range net.Stations {
		x := (float64(s.X) - minX) * scale
		y := (maxY - float64(s.Y)) * scale
		p := &Point{X: x, Y: y, Name: name}
		points = append(points, p)
		ptMap[name] = p
	}

	// INFO reset bounds variables for the projected points
	fMinX, fMaxX := math.MaxFloat64, -math.MaxFloat64
	fMinY, fMaxY := math.MaxFloat64, -math.MaxFloat64
	// INFO recalculate bounds based on scaled coordinates
	for _, p := range points {
		if p.X < fMinX {
			fMinX = p.X
		}
		if p.X > fMaxX {
			fMaxX = p.X
		}
		if p.Y < fMinY {
			fMinY = p.Y
		}
		if p.Y > fMaxY {
			fMaxY = p.Y
		}
	}

	// INFO add padding to ensure labels don't get cut off
	pad := 100.0
	fMinX -= pad
	fMaxX += pad
	fMinY -= pad
	fMaxY += pad

	// INFO format viewbox string for svg element
	viewBox := fmt.Sprintf("%.2f %.2f %.2f %.2f", fMinX, fMinY, (fMaxX - fMinX), (fMaxY - fMinY))

	// INFO prepare display station objects
	var stations []DisplayStation
	coordMap := make(map[string][2]float64)
	for _, p := range points {
		coordMap[p.Name] = [2]float64{p.X, p.Y}
	}

	// INFO calculate degree of connectivity for dead end detection
	degree := make(map[string]int)
	for from, neighbors := range net.Conns {
		for range neighbors {
			degree[from]++
		}
	}

	// INFO iterate points to assign visual classes
	for _, p := range points {
		isStart := (p.Name == startNode)
		isEnd := endNodes[p.Name]
		isDeadEnd := (degree[p.Name] == 1)

		isMajor := false
		labelClass := "top"
		typeClass := "normal"

		// INFO assign classes based on station role
		if isStart {
			isMajor = true
			labelClass = "bottom"
			typeClass = "start"
		} else if isEnd {
			isMajor = true
			labelClass = "top"
			typeClass = "end"
		} else if isDeadEnd {
			isMajor = true
			labelClass = "top"
			typeClass = "deadend"
		}

		// INFO append configured station to list
		stations = append(stations, DisplayStation{
			Name:       p.Name,
			X:          coordMap[p.Name][0],
			Y:          coordMap[p.Name][1],
			IsMajor:    isMajor,
			IsUsed:     drawnStations[p.Name],
			LabelClass: labelClass,
			TypeClass:  typeClass,
		})
	}

	// INFO prepare connections for rendering
	var connections []DisplayConnection
	renderedEdges := make(map[string]bool)

	// INFO iterate all connections in the network
	for from, neighbors := range net.Conns {
		for _, to := range neighbors {
			// INFO sort names to avoid duplicates
			names := []string{from, to}
			sort.Strings(names)
			edgeKey := names[0] + "||" + names[1]

			// INFO skip if already processed
			if renderedEdges[edgeKey] {
				continue
			}
			renderedEdges[edgeKey] = true

			isUsed := drawnEdges[edgeKey]
			start := coordMap[from]
			end := coordMap[to]

			// INFO calculate the orthogonal corner point
			corner := getConsistentCorner(start, end, from, to)

			// INFO construct svg path data using L shape logic
			path := fmt.Sprintf("M %.2f %.2f L %.2f %.2f L %.2f %.2f",
				start[0], start[1], corner[0], corner[1], end[0], end[1])

			connections = append(connections, DisplayConnection{
				Path:   path,
				IsUsed: isUsed,
			})
		}
	}

	// INFO prepare train animations
	var trainAnims []TrainAnim
	totalTurns := len(turns)
	// INFO list of distinct colors for trains
	colors := []string{"#00f2ff", "#ff0055", "#ccff00", "#bf00ff", "#ffaa00", "#00ff99", "#ffcc00", "#ff00ff"}

	// INFO generate keyframes for each train history
	for id, path := range history {
		var kf []string
		for i := 0; i < len(path); i++ {
			currName := path[i]
			currPos := coordMap[currName]
			// INFO calculate percentage completion for css keyframe
			basePct := (float64(i) / float64(totalTurns)) * 100

			// INFO add keyframe at the station
			kf = append(kf, fmt.Sprintf("%.2f%% { transform: translate(%.2fpx, %.2fpx); }",
				basePct, currPos[0], currPos[1]))

			// INFO if not the last step interpolate movement
			if i < len(path)-1 {
				nextName := path[i+1]
				if currName != nextName {
					nextPos := coordMap[nextName]
					// INFO calculate corner for accurate path following
					corner := getConsistentCorner(currPos, nextPos, currName, nextName)

					// INFO calculate distances to interpolate speed correctly
					d1 := math.Hypot(corner[0]-currPos[0], corner[1]-currPos[1])
					d2 := math.Hypot(nextPos[0]-corner[0], nextPos[1]-corner[1])
					totalDist := d1 + d2

					if totalDist > 0 {
						// INFO calculate timing ratio based on segment lengths
						ratio := d1 / totalDist
						turnSize := (1.0 / float64(totalTurns)) * 100
						cornerPct := basePct + (turnSize * ratio)

						// INFO add keyframe at the corner point
						kf = append(kf, fmt.Sprintf("%.2f%% { transform: translate(%.2fpx, %.2fpx); }",
							cornerPct, corner[0], corner[1]))
					}
				}
			}
		}

		// INFO structure for calculating schedule display blocks
		type Window struct {
			Station string
			Start   int
			End     int
		}
		var windows []Window
		// INFO collapse consecutive turns at same station into a window
		if len(path) > 0 {
			currentWin := Window{Station: path[0], Start: 0, End: 0}
			for i := 1; i < len(path); i++ {
				if path[i] == currentWin.Station {
					currentWin.End = i
				} else {
					windows = append(windows, currentWin)
					currentWin = Window{Station: path[i], Start: i, End: i}
				}
			}
			windows = append(windows, currentWin)
		}

		// INFO generate animation stops for the ui panel
		var routeStops []RouteStop
		for idx, w := range windows {
			animName := fmt.Sprintf("txt-%d-%d", id, idx)
			hlStart := (float64(w.Start) / float64(totalTurns)) * 100
			hlEnd := (float64(w.End+1) / float64(totalTurns)) * 100

			// INFO logic to determine when text should appear
			visStartTurn := w.Start
			if idx > 0 {
				visStartTurn = windows[idx-1].Start
			}
			visEndTurn := w.End + 1
			if idx < len(windows)-1 {
				visEndTurn = windows[idx+1].End + 1
			}
			visStart := (float64(visStartTurn) / float64(totalTurns)) * 100
			visEnd := (float64(visEndTurn) / float64(totalTurns)) * 100

			// INFO complicated keyframes to handle text fade in out
			txtKf := fmt.Sprintf(`
				0%% { max-width: 0; padding: 0; opacity: 0; margin: 0; }
				%.2f%% { max-width: 0; padding: 0; opacity: 0; margin: 0; }
				%.2f%% { max-width: 150px; padding: 4px 8px; opacity: 0.4; margin: 0 2px; color: #888; border-color: transparent; } 
				%.2f%% { max-width: 150px; padding: 4px 8px; opacity: 1; margin: 0 2px; color: #fff; border-color: currentColor; background: rgba(255,255,255,0.1); font-weight: bold; }
				%.2f%% { max-width: 150px; padding: 4px 8px; opacity: 1; margin: 0 2px; color: #fff; border-color: currentColor; background: rgba(255,255,255,0.1); font-weight: bold; }
				%.2f%% { max-width: 150px; padding: 4px 8px; opacity: 0.4; margin: 0 2px; color: #888; border-color: transparent; }
				%.2f%% { max-width: 0; padding: 0; opacity: 0; margin: 0; }
				100%% { max-width: 0; padding: 0; opacity: 0; margin: 0; }
			`, math.Max(0, visStart-0.1), visStart, hlStart, hlEnd, visEnd, math.Min(100, visEnd+0.1))

			routeStops = append(routeStops, RouteStop{Name: w.Station, AnimName: animName, Keyframes: txtKf})
		}

		// INFO assign color cyclically
		c := colors[(id-1)%len(colors)]
		originName := "?"
		destName := "?"
		if len(path) > 0 {
			originName = path[0]
			destName = path[len(path)-1]
		}

		trainAnims = append(trainAnims, TrainAnim{
			ID: id, Color: c, Keyframes: strings.Join(kf, " "),
			Origin: originName, Dest: destName, Route: routeStops,
		})
	}

	// INFO construct final data object
	data := VisData{
		Stations:    stations,
		Connections: connections,
		Trains:      trainAnims,
		TotalTime:   fmt.Sprintf("%ds", int(math.Max(float64(len(turns)), 2.0))),
		ViewBox:     viewBox,
	}

	// INFO parse and execute template
	t, err := template.New("web").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return t.Execute(f, data)
}

// INFO embedded html css template for the visualization
const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Pathfinder Live</title>
    <style>
        /* INFO global body styling for dark theme application */
        body { 
            background: #09090b; 
            margin: 0; 
            height: 100vh; 
            display: flex;
            flex-direction: column; 
            font-family: 'Segoe UI', monospace;
            color: #ececec;
        }

        /* INFO main map container styling */
        .map-wrapper {
            flex: 3; 
            width: 100%;
            height: 100%; 
            overflow: hidden; 
            background: radial-gradient(circle at center, #18181b 0%, #000 100%);
            border-bottom: 2px solid #333;
            display: flex;
            justify-content: center;
            align-items: center;
            position: relative;
        }

        /* INFO floating legend box positioning */
        .legend {
            position: absolute;
            top: 20px;
            left: 20px;
            background: rgba(10, 10, 12, 0.9);
            padding: 15px;
            border-radius: 8px;
            border: 1px solid #333;
            pointer-events: none;
            z-index: 100;
            box-shadow: 0 4px 12px rgba(0,0,0,0.5);
        }
        /* INFO legend typography styles */
        .legend-title { font-weight: bold; margin-bottom: 8px; color: #fff; font-size: 13px; text-transform: uppercase; letter-spacing: 1px; }
        .legend-item { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; font-size: 12px; color: #bbb; }
        .symbol { display: block; width: 16px; flex-shrink: 0; }
        
        /* INFO specific legend symbol styles */
        .sym-line-used { height: 3px; background: #555; }
        .sym-line-unused { height: 0; border-top: 2px dashed #444; }
        .sym-dot-used { width: 8px; height: 8px; background: #eee; border-radius: 50%; margin: 0 4px; }
        .sym-dot-unused { width: 8px; height: 8px; background: #555; border-radius: 50%; margin: 0 4px; }
        .sym-start { color: #00f2ff; font-weight: bold; }
        .sym-end { color: #fff; font-weight: bold; }

        /* INFO ensure svg fills the wrapper */
        svg { width: 100%; height: 100%; display: block; }

        /* INFO basic track styling */
        path.track {
            fill: none;
            stroke-width: 2; 
            stroke-linecap: round;
            stroke-linejoin: round;
            vector-effect: non-scaling-stroke;
            transition: stroke 0.3s;
        }
        /* INFO bright solid stroke for active paths */
        path.track.used { stroke: #444; stroke-width: 3; }
        /* INFO brighter dashed stroke for unused paths */
        path.track.unused { stroke: #444; stroke-dasharray: 4; stroke-width: 1; }

        /* INFO group container for station elements */
        .station-group { position: relative; z-index: 10; }

        /* INFO base station circle styling */
        .station {
            stroke-width: 1;
            vector-effect: non-scaling-stroke;
            transition: all 0.2s;
            cursor: default;
        }

        /* INFO size classes for active stations */
        .station.used.major { fill: #eee; stroke: #fff; r: 18; }
        .station.used.minor { fill: #555; stroke: none; r: 10; }
        
        /* INFO solid grey dots for unused stations for visibility */
        .station.unused { 
            fill: #555; 
            stroke: #222; 
            stroke-width: 1px; 
            r: 8; 
        }

        /* INFO hover effects for interactivity */
        .station:hover { fill: #fff !important; r: 25 !important; }
        .station:hover + .label { display: block; opacity: 1; }

        /* INFO station label typography */
        .label {
            fill: #fff;
            font-size: 18px; 
            pointer-events: none;
            text-anchor: middle;
            font-weight: 800;
            text-shadow: -2px -2px 0 #000, 2px -2px 0 #000, -2px 2px 0 #000, 2px 2px 0 #000;
        }
        
        /* INFO specific color coding for start and end labels */
        .label.start { fill: #00f2ff; font-size: 42px; text-transform: uppercase; font-weight: 900; }
        .label.end { fill: #fff; font-size: 42px; text-transform: uppercase; font-weight: 900; }
        .label.deadend { fill: #ffcc00; font-size: 20px; }

        /* INFO offset classes to positioning labels */
        .label.top { transform: translateY(-25px); }
        .label.bottom { transform: translateY(35px); }
        
        /* INFO toggle visibility for minor labels */
        .label.minor { display: none; }
        .label.major { display: block; }

        /* INFO container for train dot and label animation */
        .train-wrapper {
            animation-duration: {{.TotalTime}};
            animation-timing-function: linear;
            animation-fill-mode: forwards;
            animation-iteration-count: infinite;
        }
        
        /* INFO train circle styling */
        .train-dot {
            r: 15; 
            stroke: #fff;
            stroke-width: 2;
            vector-effect: non-scaling-stroke;
        }

        /* INFO train identifier text styling */
        .train-label {
            font-size: 28px; 
            fill: #fff;
            text-anchor: middle;
            font-weight: 900;
            stroke: #000;
            stroke-width: 4px;
            paint-order: stroke; 
            pointer-events: none;
        }

        /* INFO bottom schedule panel container */
        .schedule-wrapper {
            flex: 1; 
            background: #0c0c0e;
            padding: 15px 20px;
            overflow-y: auto;
            display: flex;
            flex-direction: column;
            gap: 12px;
            box-shadow: 0 -5px 20px rgba(0,0,0,0.5);
        }

        /* INFO single train schedule row */
        .train-row {
            display: flex;
            align-items: center;
            border-bottom: 1px solid #222;
            padding-bottom: 8px;
            height: 40px; 
        }

        /* INFO train name and icon styling */
        .train-title {
            min-width: 60px;
            font-weight: bold;
            font-size: 14px;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        /* INFO small colored dot indicator */
        .dot { width: 10px; height: 10px; border-radius: 50%; }

        /* INFO container for the timeline bar */
        .route-container {
            display: flex;
            align-items: center;
            flex-grow: 1;
            overflow: hidden; 
            padding: 0 10px;
        }

        /* INFO badges for origin and destination */
        .badge {
            font-size: 10px;
            padding: 2px 6px;
            border-radius: 3px;
            background: #222;
            color: #888;
            white-space: nowrap;
            text-transform: uppercase;
        }

        /* INFO animated boxes for current station stops */
        .stop-item {
            font-size: 12px;
            white-space: nowrap;
            border-radius: 4px;
            border: 1px solid transparent;
            transition: all 0.2s;
            overflow: hidden; 
            background: rgba(255,255,255,0.1); 
            color: #fff;
            animation-duration: {{.TotalTime}};
            animation-timing-function: linear;
            animation-fill-mode: forwards;
            animation-iteration-count: infinite;
        }

        /* INFO thin connection line in schedule */
        .connector { flex-grow: 1; height: 1px; background: #333; margin: 0 10px; }

        /* INFO dynamic keyframe generation loop */
        {{range .Trains}}
            {{$trainColor := .Color}}
            /* INFO train specific movement animation */
            @keyframes anim-t{{.ID}} { {{.Keyframes}} }
            
            #t{{.ID}} { 
                animation-name: anim-t{{.ID}}; 
                fill: {{$trainColor}}; 
            }
            
            {{range .Route}}
                /* INFO schedule text fade animation */
                @keyframes {{.AnimName}} { {{.Keyframes}} }
                .{{.AnimName}} { animation-name: {{.AnimName}}; }
            {{end}}
        {{end}}
    </style>
</head>
<body>
    <div class="map-wrapper">
        <div class="legend">
            <div class="legend-title">Map Legend</div>
            <div class="legend-item"><span class="symbol sym-line-used"></span> Active Route</div>
            <div class="legend-item"><span class="symbol sym-line-unused"></span> Unused Track</div>
            <div class="legend-item"><span class="symbol sym-dot-used"></span> Visited Station</div>
            <div class="legend-item"><span class="symbol sym-dot-unused"></span> Unused Station</div>
            <div class="legend-item"><span class="symbol sym-start">S</span> Start Station</div>
            <div class="legend-item"><span class="symbol sym-end">E</span> End Station</div>
        </div>

        <svg viewBox="{{.ViewBox}}">
            <g id="tracks">
                {{range .Connections}}
                <path class="track {{if .IsUsed}}used{{else}}unused{{end}}" d="{{.Path}}" />
                {{end}}
            </g>
            
            <g id="stations">
                {{range .Stations}}
                <g class="station-group" transform="translate({{.X}}, {{.Y}})">
                    <circle class="station {{if .IsUsed}}used{{else}}unused{{end}} {{if .IsMajor}}major{{else}}minor{{end}}" />
                    <text class="label {{if .IsMajor}}major{{else}}minor{{end}} {{.LabelClass}} {{.TypeClass}}">{{.Name}}</text>
                </g>
                {{end}}
            </g>

            <g id="trains">
                {{range .Trains}}
                <g id="t{{.ID}}" class="train-wrapper">
                    <circle class="train-dot" cx="0" cy="0" />
                    <text class="train-label" x="0" y="-20">T{{.ID}}</text>
                </g>
                {{end}}
            </g>
        </svg>
    </div>

    <div class="schedule-wrapper">
        {{range .Trains}}
        <div class="train-row">
            <div class="train-title" style="color: {{.Color}}">
                <div class="dot" style="background: {{.Color}}"></div>
                T{{.ID}}
            </div>
            <div class="badge">{{.Origin}}</div>
            <div class="route-container">
                <div class="connector"></div> 
                {{range .Route}}
                    <div class="stop-item {{.AnimName}}">{{.Name}}</div>
                {{end}}
                <div class="connector"></div> 
            </div>
            <div class="badge">{{.Dest}}</div>
        </div>
        {{end}}
    </div>
</body>
</html>
`
