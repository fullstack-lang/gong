package angular

import (
	"bytes"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	gong_models "github.com/fullstack-lang/gong/go/models"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var caserEnglish = cases.Title(language.English)

func InstallMaterialLibs(modelPkg *gong_models.ModelPkg) {
	{
		start := time.Now()
		//  --skip-confirmation is necessary when executing angular without user interaction
		// otherwise, one meet the error
		// "No terminal detected. '--skip-confirmation' can be used to bypass installation confirmation.
		// Ensure package name is correct prior to '--skip-confirmation' option usage."
		cmd := exec.Command("ng", "add", "@angular/material@"+AngularMajorVersion, "--skip-confirmation")
		cmd.Dir = modelPkg.NgWorkspacePath
		ConfigureNodeEnv(cmd)
		log.Printf("Adding angular material\n")

		// https://stackoverflow.com/questions/48253268/print-the-stdout-from-exec-command-in-real-time-in-go
		var stdBuffer bytes.Buffer
		mw := io.MultiWriter(os.Stdout, &stdBuffer)

		cmd.Stdout = mw
		cmd.Stderr = mw

		log.Println(cmd.String())
		log.Println(stdBuffer.String())

		// Execute the command
		if err := cmd.Run(); err != nil {
			log.Panic(err)
		}
		log.Printf("ng add material is over and took %s", time.Since(start))
	}
	{
		start := time.Now()
		//  --skip-confirmation is necessary when executing angular without user interaction
		// otherwise, one meet the error
		// "No terminal detected. '--skip-confirmation' can be used to bypass installation confirmation.
		// Ensure package name is correct prior to '--skip-confirmation' option usage."
		cmd := exec.Command("npm", "install", "@angular/animations@"+AngularMajorVersion, "--legacy-peer-deps")
		cmd.Dir = modelPkg.NgWorkspacePath
		ConfigureNodeEnv(cmd)
		log.Printf("Adding angular animation\n")

		// https://stackoverflow.com/questions/48253268/print-the-stdout-from-exec-command-in-real-time-in-go
		var stdBuffer bytes.Buffer
		mw := io.MultiWriter(os.Stdout, &stdBuffer)

		cmd.Stdout = mw
		cmd.Stderr = mw

		log.Println(cmd.String())
		log.Println(stdBuffer.String())

		// Execute the command
		if err := cmd.Run(); err != nil {
			log.Panic(err)
		}
		log.Printf("ng add animation is over and took %s", time.Since(start))
	}

	if err := EnsurePackageJsonAngularThreeOverrides(filepath.Join(modelPkg.NgWorkspacePath, "package.json")); err != nil {
		log.Panic(err)
	}

	{
		start := time.Now()
		cmd := exec.Command("npm", "install",
			"tone@^15.0.4",
			"ngx-markdown@"+AngularMajorVersion,
			"marked@^18.0.0",
			"marked-katex-extension@^5.1.12",
			"katex@^0.16.21",
			"material-symbols@^0.45.1",
			"three@^0.182.0",
			"angular-three@^4.2.2",
			"angular-three-soba@^4.2.2",
			"camera-controls@^2.10.1",
			"maath@^0.10.8",
			"ngxtension@^7.2.0",
			"three-stdlib@^2.36.1",
			"maplibre-gl@^6.17.0",
			"@cesium/engine@^26.5.0",
			"--legacy-peer-deps")
		cmd.Dir = modelPkg.NgWorkspacePath
		ConfigureNodeEnv(cmd)
		log.Printf("Installing some packages\n")

		// https://stackoverflow.com/questions/48253268/print-the-stdout-from-exec-command-in-real-time-in-go
		var stdBuffer bytes.Buffer
		mw := io.MultiWriter(os.Stdout, &stdBuffer)

		cmd.Stdout = mw
		cmd.Stderr = mw

		log.Println(cmd.String())
		log.Println(stdBuffer.String())

		// Execute the command
		if err := cmd.Run(); err != nil {
			log.Panic(err)
		}
		log.Printf("npm install is over and took %s", time.Since(start))
	}
	{
		start := time.Now()
		cmd := exec.Command("npm", "install",
			"--save-dev",
			"@types/three@^0.182.0",
			"--legacy-peer-deps")
		cmd.Dir = modelPkg.NgWorkspacePath
		ConfigureNodeEnv(cmd)
		log.Printf("Installing dev packages\n")

		var stdBuffer bytes.Buffer
		mw := io.MultiWriter(os.Stdout, &stdBuffer)

		cmd.Stdout = mw
		cmd.Stderr = mw

		log.Println(cmd.String())
		log.Println(stdBuffer.String())

		// Execute the command
		if err := cmd.Run(); err != nil {
			log.Panic(err)
		}
		log.Printf("npm install dev is over and took %s", time.Since(start))
	}

	// generate default app.component.ts, app.component.html and app.module.ts
	{
		gong_models.VerySimpleCodeGenerator(
			modelPkg,
			filepath.Join(modelPkg.NgWorkspacePath, "src/app/app.config.ts"),
			NgFileAppConfig)

		gong_models.VerySimpleCodeGenerator(
			modelPkg,
			filepath.Join(modelPkg.NgWorkspacePath, "src/index.html"),
			NgFileIndex)

		gong_models.VerySimpleCodeGenerator(
			modelPkg,
			filepath.Join(modelPkg.NgWorkspacePath, "src/app/app.ts"),
			NgFileAppTs)

	}

}
