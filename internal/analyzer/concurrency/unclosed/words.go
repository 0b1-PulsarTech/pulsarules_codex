package unclosed

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type words struct {
	opens, uses, borrowers []string
	suggestion             string
}

func vocabulary(lang language.ID) (words, bool) {
	switch lang {
	case language.Go:
		return goWords(), true
	case language.Python:
		return pythonWords(), true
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
