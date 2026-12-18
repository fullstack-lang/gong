# 1. Domain-Specific Modeling (DSM) in the Browser

> [!NOTE]
> On average, the file to download is heavy (50 MB). Download the zip (50 MB) if you want to have it locally.

## Systems Engineering

- **Project plannning**: [Project](https://fullstack-lang.github.io/gong/project-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/project-app-portable.zip)) supports the definition of Product Breakdown Structures (PBS), Work Breakdown Structures (WBS), task resource allocation, and execution planning.

- **Capture of stakeholder needs and the architecture viewpoints**: [Capture](https://fullstack-lang.github.io/gong/capture-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/capture-app-portable.zip)) enables capturing stakeholder needs, operational concerns, high-level requirements, analysis concepts, and required architecture views in accordance with ISO 42010. A reference model of ISO 15288 process modeling requirements is provided as an example.

- **Structured technical publication authoring**: [Book](https://fullstack-lang.github.io/gong/book-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/book-app-portable.zip)) supports authoring structured publications with hierarchical chapters, narrative Markdown paragraphs, callouts, embedded SVG/raster figures, and static HTML website generation.

- **Modelling Management Plan (capture-to-book correspondence)**: [MMP](https://fullstack-lang.github.io/gong/mmp-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/mmp-app-portable.zip)) composes stakeholder needs and architecture viewpoints (`Capture`) with structured publications (`Book`) in a unified multi-DSM workbench, weaving stakeholders, concerns, viewpoints, concepts, deliverables, and live SVG diagrams into an ISO/IEC/IEEE 42010 Modelling Management Plan website.

- **Requirements engineering and traceability**: [Req](https://fullstack-lang.github.io/gong/req-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/req-app-portable.zip)) supports authoring structured specification hierarchies, typed requirement objects, traceability relations, and exporting specifications to the OMG Requirements Interchange Format (ReqIF 1.2).

- **Stakeholder processes modeling**: [Process](https://fullstack-lang.github.io/gong/process-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/process-app-portable.zip)) facilitates the modeling of operational processes, participant swimlanes, tasks, data flows, and control flows, based on Business Process Model and Notation (BPMN) concepts.

- **Architecture and interface management**: [Structure](https://fullstack-lang.github.io/gong/structure-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/structure-app-portable.zip)) provides modeling capabilities for system architectures, hierarchical component breakdowns, ports, and data/control flows (inspired by SysML Block Definition Diagrams).

- **Process-to-structure architecture correspondence**: [Archi](https://fullstack-lang.github.io/gong/archi-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/archi-app-portable.zip)) composes operational process (`Process`) and system architecture (`Structure`) viewpoints in a unified multi-DSM workbench, managing resource allocations and data correspondences across viewpoints in accordance with ISO/IEC/IEEE 42010.

- **ArchiMate 3.2 enterprise architecture modeling**: [Archimate](https://fullstack-lang.github.io/gong/archimate-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/archimate-app-portable.zip)) supports authoring and editing ArchiMate 3.2 models across all layers, viewpoints, Sketch views, and Canvas views, with bidirectional import and export for both Archi native XML (`.archimate`) and The Open Group ArchiMate 3.x Model Exchange XML (`.xml`).

- **State machine modeling**: [Statemachines](https://fullstack-lang.github.io/gong/statemachines-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/statemachines-app-portable.zip)) supports specifying discrete state machines, composite states, transitions, events, and actions (analogous to UML State Machine diagrams).

- **Requirements interchange format inspection**: [Reqif](https://fullstack-lang.github.io/gong/reqif-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/reqif-app-portable.zip)) provides an inspection tool for files conforming to the Requirements Interchange Format (ReqIF).

## Aeronautical Information Management (AIXM)

- **Airspaces**: [Airspace](https://fullstack-lang.github.io/gong/airspace-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/airspace-app-portable.zip)) provides 2D (MapLibre) and 3D (Cesium) aeronautical visualization, inspection, XSD semantic validation, and XML/Go round-trip for AIXM 5.1.1 airspaces, control sectors, and geographic borders.

- **Navigation aids and waypoints**: [Navaid](https://fullstack-lang.github.io/gong/navaid-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/navaid-app-portable.zip)) provides 2D (MapLibre) and 3D (Cesium) aeronautical visualization, inspection, XSD semantic validation, and XML/Go round-trip for AIXM 5.1.1 navigation aids (VOR, DME, TACAN, NDB, ILS), designated waypoints, bearings/distances, and surveillance radars.

## Prospective Analysis

- [Scenario](https://fullstack-lang.github.io/gong/scenario-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/scenario-app-portable.zip)): exploration of operational scenarios, actor state evolutions, timeline trajectories, and parameter trade-offs.
- [Floss](https://fullstack-lang.github.io/gong/floss-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/floss-app-portable.zip)): analysis of system complexity, performance, and effort trade-offs (based on de Weck's FLOSS equations).

## Configuration and Version Management

- **Browser-native Git repository management**: [Git](https://fullstack-lang.github.io/gong/git-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/git-app-portable.zip)) enables opening local directories via the browser File System Access API, initializing `.git` repositories (`git init`), inspecting unified working-tree and staged diffs, staging/unstaging files, authoring commits, and browsing commit history entirely in WebAssembly without requiring a local Git installation.

## Stage Inspection and Diagnostics

Diagrams are rendered using Scalable Vector Graphics (SVG). Gong provides a Go-based representation (Go stage) for SVG rendering.

- [SVG](https://fullstack-lang.github.io/gong/svg-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/svg-app-portable.zip)): inspection and analysis of SVG Go stages.

## Illustrative Demonstrations

- [Barrgraph](https://fullstack-lang.github.io/gong/barrgraph-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/barrgraph-app-portable.zip)): visualization and editing of Alfred Barr's genealogical chart of modern art movements and artistic influences.
- [Phylla](https://fullstack-lang.github.io/gong/phylla-app-portable.html) ([zip](https://fullstack-lang.github.io/gong/phylla-app-portable.zip)): exploration of botanical phyllotaxis spiral patterns, 2D/3D plant geometries, and generative designs.

# 2. Rationale

Gong is a framework designed to minimize complexity for developping Domain-Specific Modeling (DSM) tool.

A DSM tool enables users to manage and visualize domain data through interactive diagrams. The underlying data model implements the abstract syntax of the DSM, while the diagrams represent the concrete visual syntax of the DSM.

A DSM can be developped using General Purpose Modeling Languages (GPML) such as UML or SysML, which are comprehensive standards encompassing hundreds of abstract and concrete syntax elements. However, tailoring (extending & checking the semantic) a model to a specialized domain typically necessitates extensive subsetting—restricting usage to a narrow portion of the standard—as well as profiling (stereotypes) to adapt generic concepts to domain-specific needs.

Gong enables the construction and evolution of a DSM directly from go, a General Purpose Programming Language (GPPL). Development can begin from a baseline domain model (such as Structure or Project), with abstract and concrete syntax elements introduced incrementally as domain requirements mature. Go and Gong reduces the complexity of the extensibility and semantic checkability of the model.

# 3. "Hello World" Web Application Example

## 3.1. Prerequisites

- Go 1.26 or later (refer to https://go.dev/doc/install)

## 3.2. Code Generation and Execution

Execute the following commands in a terminal:

```bash
go install github.com/fullstack-lang/gong/go/cmd/gong@main
mkdir helloworld
cd helloworld
mkdir go
mkdir go/models
echo "package models
type Hello struct {
  Name string
  HelloType HelloType
}" > go/models/hello.go
echo "package models
type Country struct {
  Name string
  Hello *Hello
  AlternateHellos []*Hello
}" > go/models/country.go
echo "package models
type HelloType string
const (
  Casual HelloType = \"Casual\"
  Formal HelloType = \"Formal\"
)" > go/models/hello_type.go
gong generate go/models
cd go/cmd/helloworld
./helloworld data/stage
cd ../../../..
rm -rf helloworld
```

Once running, navigate to [http://localhost:8080](http://localhost:8080) to inspect and edit the model instances:

![helloworld.png](docs/images/helloworld.png)

# 4. Building from Source

```bash
git clone https://github.com/fullstack-lang/gong
cd gong/go/cmd/gong
go install
cd ../../..
./scripts/run_gong_conditionally.sh
```

# 5. Project Status

Gong is currently in active development, do not use in production.

# 6. License and Copyright

The source code in this repository is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

**Exceptions:**
* The data in `dsm/barrgraph/go/cmd/barrgraph/data/cubism and abstract art.go` and the diagrams it generates are copyrighted by MoMA & Alfred Barr's estate.
* The data in `dsm/phylla/go/cmd/phylla/data/stage.go` and the design objects it generates are copyrighted by Valerie Rostaing, Itamar Burstein and Thomas Peugeot.

Please refer to the [NOTICE](NOTICE) file for more information.
