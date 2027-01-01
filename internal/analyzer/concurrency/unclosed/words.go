package unclosed

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type words struct {
	opens, uses, borrowers []string
	// Taking a lock and never giving it up is a choice to hold the file.
	locks, unlocks []string
	suggestion     string
}

func vocabulary(lang language.ID) (words, bool) {
	switch lang {
	case language.Go:
		return goWords(), true
	case language.Python:
		return pythonWords(), true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return scriptWords(), true
	case language.Dart:
		return dartWords(), true
	}
	return words{}, false
}

func goWords() words {
	return words{
		opens: strings.Fields("os.Open os.Create os.OpenFile os.CreateTemp os.OpenRoot " +
			"os.OpenInRoot"),
		uses: strings.Fields("Name Read Write WriteString Seek Stat Sync Truncate Chmod Chown " +
			"ReadAt WriteAt ReadFrom WriteTo Readdir Readdirnames ReadDir SetDeadline " +
			"OpenFile MkdirAll Mkdir Remove Lstat ReadFile WriteFile Rename"),
		borrowers: strings.Fields("io.ReadAll io/ioutil.ReadAll io.Copy io.CopyN io.CopyBuffer " +
			"io.ReadFull io.ReadAtLeast io.WriteString fmt.Fprint fmt.Fprintf fmt.Fprintln " +
			"fmt.Fscan fmt.Fscanf fmt.Fscanln encoding/binary.Read encoding/binary.Write " +
			"encoding/json.NewDecoder().Decode encoding/json.NewEncoder().Encode " +
			"encoding/gob.NewDecoder().Decode encoding/gob.NewEncoder().Encode " +
			"encoding/xml.NewDecoder().Decode encoding/xml.NewEncoder().Encode " +
			"encoding/csv.NewReader().ReadAll image.Decode image.DecodeConfig " +
			"image/png.Encode image/png.Decode image/jpeg.Encode image/jpeg.Decode " +
			"runtime/pprof.WriteHeapProfile"),
		suggestion: "add defer file.Close() after the error check",
	}
}

func pythonWords() words {
	return words{
		opens: strings.Fields("io.open codecs.open gzip.open bz2.open lzma.open tarfile.open " +
			"zipfile.ZipFile os.fdopen tempfile.TemporaryFile aiofiles.open"),
		uses: strings.Fields("read readline readlines readinto read1 peek write writelines " +
			"seek tell flush truncate readable writable seekable isatty @iter name@value " +
			"mode@value closed@value encoding@value namelist infolist getinfo extract extractall printdir testzip " +
			"setpassword writestr getnames getmembers getmember add addfile next"),
		borrowers: strings.Fields("json.load json.dump pickle.load pickle.dump marshal.load " +
			"marshal.dump plistlib.load plistlib.dump tomllib.load yaml.load yaml.safe_load " +
			"yaml.dump yaml.safe_dump shutil.copyfileobj print#file list sorted"),
		suggestion: "open it in a with block",
	}
}

func scriptWords() words {
	calls := strings.Fields("readSync writeSync fstatSync ftruncateSync fsyncSync " +
		"fdatasyncSync futimesSync fchmodSync fchownSync readvSync writevSync readFileSync " +
		"writeFileSync appendFileSync")
	prefixes := []string{"", "node:"}
	members := []string{"openSync", "createWriteStream", "promises.open"}
	opens := make([]string, 0, 2+len(prefixes)*(len(members)+1))
	opens = append(opens, "Deno.open", "Deno.openSync")
	borrowers := make([]string, 0, len(prefixes)*len(calls))
	for _, prefix := range prefixes {
		opens = append(opens, prefix+"fs/promises.open")
		for _, member := range members {
			opens = append(opens, prefix+"fs."+member)
		}
		for _, call := range calls {
			borrowers = append(borrowers, prefix+"fs."+call)
		}
	}
	return words{
		opens: opens,
		uses: strings.Fields("write cork uncork read stat truncate " +
			"sync datasync appendFile readFile writeFile chmod utimes readv writev"),
		borrowers:  borrowers,
		suggestion: "close it in a finally block",
	}
}

func dartWords() words {
	members := strings.Fields("read readInto readByte write writeln writeAll writeByte " +
		"writeString writeFrom writeCharCode add addStream length position setPosition lock " +
		"unlock truncate flush")
	// Only these answer with something other than the handle itself.
	readers := strings.Fields("read readInto readByte length position")
	uses := make([]string, 0, 2*(len(members)+len(readers)+1))
	uses = append(uses, "path@value", "encoding@value")
	for _, member := range members {
		uses = append(uses, member, member+"Sync")
	}
	for _, reader := range readers {
		uses = append(uses, reader+"@result", reader+"Sync@result")
	}
	return words{
		opens:      []string{"open", "openSync", "openWrite"},
		locks:      []string{"lock", "lockSync"},
		unlocks:    []string{"unlock", "unlockSync"},
		uses:       uses,
		suggestion: "close it in a finally block",
	}
}
