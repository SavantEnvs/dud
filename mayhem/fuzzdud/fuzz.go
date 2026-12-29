package fuzzdud

import (
    "os"
    "path/filepath"
    "strconv"
    fuzz "github.com/AdaLogics/go-fuzz-headers"

    "github.com/kevin-hanselman/dud/src/artifact"
    "github.com/kevin-hanselman/dud/src/cache"
    "github.com/kevin-hanselman/dud/src/fsutil"
    "github.com/kevin-hanselman/dud/src/stage"
)

// root is the per-input scratch directory. Every path string the fuzzer
// chooses is joined under it, so absolute paths and ".." cannot reach files
// outside it (the harness also chdirs into it for relative paths).
var root string

func confine(s string) string {
    return filepath.Join(root, filepath.Clean("/"+s))
}

func mayhemit(bytes []byte) int {

    var num int
    if len(bytes) > 2 {
        num, _ = strconv.Atoi(string(bytes[0]))
        bytes = bytes[1:]
        fuzzConsumer := fuzz.NewConsumer(bytes)
        
        switch num {

            case 0:
                testDir, _ := fuzzConsumer.GetString()
                testDir = confine(testDir)
                cache.NewLocalCache(testDir)
                return 0

            case 1:
                testPath, _ := fuzzConsumer.GetString()
                testCache := &cache.LocalCache{}
                err := fuzzConsumer.GenerateStruct(testCache)
                if err != nil {
                    return 0
                }

                testCache.PathForChecksum(testPath)
                return 0

            case 2:
                var testMap map[string]*artifact.Artifact
                testCache := &cache.LocalCache{}
                testDst, _ := fuzzConsumer.GetString()
                testDst = confine(testDst)
                err := fuzzConsumer.FuzzMap(&testMap)
                if err != nil {
                    return 0
                }

                err = fuzzConsumer.GenerateStruct(testCache)
                if err != nil {
                    return 0
                }
                for _, a := range testMap {
                    if a != nil {
                        a.Path = confine(a.Path)
                    }
                }

                testCache.Push(testDst, testMap)
                return 0

            case 3:
                testBool, _ := fuzzConsumer.GetBool()
                testDir, _ := fuzzConsumer.GetString()
                testDir = confine(testDir)
                testCache := &cache.LocalCache{}
                testArtifact := artifact.Artifact{}
                err := fuzzConsumer.GenerateStruct(testCache)
                if err != nil {
                    return 0
                }

                err = fuzzConsumer.GenerateStruct(&testArtifact)
                if err != nil {
                    return 0
                }

                testArtifact.Path = confine(testArtifact.Path)
                testCache.Status(testDir, testArtifact, testBool)
                return 0

            case 4:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)
                testBool, _ := fuzzConsumer.GetBool()

                fsutil.Exists(testPath, testBool)
                return 0

            case 5:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)

                fsutil.IsLink(testPath)
                return 0

            case 6:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)

                fsutil.IsRegularFile(testPath)
                return 0

            case 7:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)

                fsutil.FileStatusFromPath(testPath)
                return 0

            case 8:
                testPathA, _ := fuzzConsumer.GetString()
                testPathA = confine(testPathA)
                testPathB, _ := fuzzConsumer.GetString()
                testPathB = confine(testPathB)

                fsutil.SameContents(testPathA, testPathB)
                return 0

            case 9:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)

                stage.FromFile(testPath)
                return 0

            case 10:
                testPath, _ := fuzzConsumer.GetString()
                testPath = confine(testPath)
                testStage := stage.Stage{}
                err := fuzzConsumer.GenerateStruct(&testStage)
                if err != nil {
                    return 0
                }

                testStage.Validate(testPath)
                return 0

            default:
                testArtifact := &artifact.Artifact{}
                testBytes, _ := fuzzConsumer.GetBytes()
                
                err := fuzzConsumer.GenerateStruct(testArtifact)
                if err != nil {
                    return 0
                }

                testArtifact.UnmarshalJSON(testBytes)
                return 0
        }
    }
    return 0
}

// Fuzz runs in a fresh scratch directory so relative paths chosen by the
// fuzzer cannot leave state behind between inputs.
func Fuzz(data []byte) int {
    dir, err := os.MkdirTemp("", "fuzzdud")
    if err != nil {
        panic(err)
    }
    defer os.RemoveAll(dir)
    root = dir
    oldwd, err := os.Getwd()
    if err != nil {
        panic(err)
    }
    if err := os.Chdir(dir); err != nil {
        panic(err)
    }
    defer os.Chdir(oldwd)
    _ = mayhemit(data)
    return 0
}
