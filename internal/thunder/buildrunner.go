package thunder
import ("crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"regexp";"time")
type BuildState string
const (Idle BuildState="Idle";Running BuildState="Running";Passed BuildState="Passed";Failed BuildState="Failed";Timeout BuildState="Timeout")
var ErrRe=regexp.MustCompile(`([\w./\\-]+\.go):(\d+):(\d+)`)
func ParseErrors(s string)[][]string{return ErrRe.FindAllStringSubmatch(s,-1)}
func CopyArtifacts(dist,out string)(int,error){os.MkdirAll(out,0755);es,_:=os.ReadDir(dist);man:=map[string]string{};n:=0
 for _,e:=range es{if e.IsDir(){continue};b,err:=os.ReadFile(filepath.Join(dist,e.Name()));if err!=nil{continue}
  os.WriteFile(filepath.Join(out,e.Name()),b,0644);h:=sha256.Sum256(b);man[e.Name()]=hex.EncodeToString(h[:]);n++}
 mb,_:=json.Marshal(man);os.WriteFile(filepath.Join(out,"manifest.json"),mb,0644);return n,nil}
var _ = io.EOF; var _ = time.Now
func MarkErrors(s string)string{return ErrRe.ReplaceAllString(s,"> $0")}
