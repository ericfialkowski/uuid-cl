package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/google/uuid"
	"github.com/jaevor/go-nanoid"
	"github.com/nrednav/cuid2"
	"github.com/oklog/ulid/v2"
	"github.com/rs/xid"
	"github.com/segmentio/ksuid"
	"go.jetify.com/typeid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	var dash bool
	var version string

	var crypt bool

	var genUuid bool
	var genCuid bool
	var genNanoid bool
	var genUlid bool
	var genXid bool
	var genObjectId bool
	var genKsuid bool
	var genTypeid bool
	var prefix string
	var demo bool
	var clipCopy bool
	var count int
	var sep string

	var length int

	flag.BoolVar(&demo, "demo", false, "Generate one of each")
	flag.BoolVar(&genUuid, "uuid", false, "Generate uuid")
	flag.BoolVar(&dash, "d", true, "Print uuid with dashes")
	flag.StringVar(&version, "v", "4", "Version of UUID to generate: 1, 2p (DEC Person), 2g (DCE Group) 4, 6, or 7")
	flag.BoolVar(&genCuid, "cuid", false, "Generate cuid")
	flag.BoolVar(&crypt, "crypt", false, "Generate cryptographic strong id (modifier to ulid)")
	flag.BoolVar(&genNanoid, "nano", false, "Generate nanoid")
	flag.BoolVar(&genUlid, "ulid", false, "Generate ulid")
	flag.BoolVar(&genXid, "xid", false, "Generate xid")
	flag.BoolVar(&genObjectId, "oid", false, "Generate MongoDB ObjectID")
	flag.BoolVar(&genKsuid, "ksuid", false, "Generate ksuid")
	flag.BoolVar(&genTypeid, "typeid", false, "Generate typeid")
	flag.StringVar(&prefix, "prefix", "", "Type prefix for a typeid: lowercase letters and underscores (modifier to typeid)")
	flag.IntVar(&count, "n", 1, "Number to generate")
	flag.StringVar(&sep, "sep", "\n", "Separator character to use when generating multiples")
	flag.IntVar(&length, "l", 0, "Length of a unique id to generate (modifier to cuid and nanoid")
	flag.BoolVar(&clipCopy, "clip", false, "Copy id to clipboard (will only be the last of multiple are generated)")
	flag.Parse()

	if demo {
		fmt.Printf("uuid: %s\n", createUUID(dash, version))
		fmt.Printf("cuid: %s\n", createCuid(length))
		fmt.Printf("nanoid: %s\n", createNanoid(length))
		fmt.Printf("ulid: %s\n", createUlid(crypt))
		fmt.Printf("xid: %s\n", createXid())
		fmt.Printf("mongodb ObjectID: %s\n", createObjectID())
		fmt.Printf("ksuid: %s\n", createKsuid())
		fmt.Printf("typeid: %s\n", createTypeid(prefix))
		os.Exit(0)
	}

	flags := []bool{genUuid, genCuid, genNanoid, genUlid, genXid, genObjectId, genKsuid, genTypeid}
	types := 0
	for _, f := range flags {
		if f {
			types++
		}
	}

	if types > 1 {
		_, _ = fmt.Fprintln(os.Stderr, "Can only create one type of identifier at a time")
		os.Exit(1)
	}

	if types == 0 {
		appName := strings.ToLower(os.Args[0])
		if strings.Contains(appName, "ksuid") {
			genKsuid = true
		} else if strings.Contains(appName, "typeid") {
			genTypeid = true
		} else if strings.Contains(appName, "uuid") {
			genUuid = true
		} else if strings.Contains(appName, "cuid") {
			genCuid = true
		} else if strings.Contains(appName, "nanoid") {
			genNanoid = true
		} else if strings.Contains(appName, "ulid") {
			genUlid = true
		} else if strings.Contains(appName, "xid") {
			genXid = true
		} else if strings.Contains(appName, "oid") {
			genObjectId = true
		}
	}

	for i := range count {
		var u string
		if genCuid {
			u = createCuid(length)
		} else if genNanoid {
			u = createNanoid(length)
		} else if genUuid {
			u = createUUID(dash, version)
		} else if genUlid {
			u = createUlid(crypt)
		} else if genXid {
			u = createXid()
		} else if genObjectId {
			u = createObjectID()
		} else if genKsuid {
			u = createKsuid()
		} else if genTypeid {
			u = createTypeid(prefix)
		}

		lastChar := sep
		if i == count-1 {
			lastChar = ""
		}

		output := fmt.Sprintf("%s%s", u, lastChar)
		if clipCopy && count == 1 {
			_ = clipboard.WriteAll(output)
		}
		fmt.Print(output)
	}
	fmt.Println()
}

func createUUID(dash bool, v string) string {
	version := strings.ToLower(v)
	var u uuid.UUID

	switch version {
	case "1":
		u = uuid.Must(uuid.NewUUID())
	case "2p":
		u = uuid.Must(uuid.NewDCEPerson())
	case "2g":
		u = uuid.Must(uuid.NewDCEGroup())
	case "4":
		u = uuid.New()
	case "6":
		u = uuid.Must(uuid.NewV6())
	case "7":
		u = uuid.Must(uuid.NewV7())
	default:
		_, _ = fmt.Fprintln(os.Stderr, "Version must be either 1, 2p, 2g, 4, 6, or 7")
		_, _ = fmt.Fprintf(os.Stderr, "Was: %s\n", v)
		os.Exit(2)
	}

	if dash {
		return fmt.Sprintf("%v", u)
	}

	return strings.ReplaceAll(u.String(), "-", "")
}

func createCuid(length int) string {
	if length < 2 || length > 32 {
		return cuid2.Generate()
	}
	generate, err := cuid2.Init(
		cuid2.WithLength(length),
	)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	return generate()
}

func createNanoid(length int) string {
	l := length
	if l < 1 {
		l = 21
	}
	generator, err := nanoid.Standard(l)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}

	return generator()
}

func createUlid(crypt bool) string {
	if crypt {
		entropy := rand.Reader
		ms := ulid.Timestamp(time.Now())
		id, err := ulid.New(ms, entropy)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(5)
		}
		return id.String()
	}
	// default to fast/less secure
	return ulid.Make().String()
}

func createXid() string {
	return xid.New().String()
}

func createObjectID() string {
	return bson.NewObjectID().Hex()
}

func createKsuid() string {
	return ksuid.New().String()
}

func createTypeid(prefix string) string {
	id, err := typeid.WithPrefix(prefix)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(6)
	}
	return id.String()
}
