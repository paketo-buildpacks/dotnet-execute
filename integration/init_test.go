package integration_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/paketo-buildpacks/occam"
	"github.com/paketo-buildpacks/occam/packagers"
	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
)

var settings struct {
	BuildpackInfo struct {
		Buildpack struct {
			ID   string
			Name string
		}
	}
	Config struct {
		ICU                     string `json:"icu"`
		DotnetCoreSDK           string `json:"dotnet-core-sdk"`
		DotnetCoreASPNetRuntime string `json:"dotnet-core-aspnet-runtime"`
		DotnetPublish           string `json:"dotnet-publish"`
		NodeEngine              string `json:"node-engine"`
		Watchexec               string `json:"watchexec"`
		Vsdbg                   string `json:"vsdbg"`
	}
	Buildpacks struct {
		DotnetExecute struct {
			Online string
		}
		DotnetCoreSDK struct {
			Online string
		}
		DotnetCoreASPNetRuntime struct {
			Online string
		}
		DotnetPublish struct {
			Online string
		}
		ICU struct {
			Online string
		}
		NodeEngine struct {
			Online string
		}
		Watchexec struct {
			Online string
		}
		Vsdbg struct {
			Online string
		}
	}
	// Apps holds the paths to apps that are published from source in the
	// testdata directory with `dotnet publish` when the suite starts.
	Apps struct {
		FrameworkDependentDeployment10 string
		FrameworkDependentExecutable10 string
		FrameworkDependentExecutable11 string
		SelfContained10                string
	}
}

func TestIntegration(t *testing.T) {
	Expect := NewWithT(t).Expect
	format.MaxLength = 0

	file, err := os.Open("../integration.json")
	Expect(err).NotTo(HaveOccurred())

	Expect(json.NewDecoder(file).Decode(&settings.Config)).To(Succeed())
	Expect(file.Close()).To(Succeed())

	file, err = os.Open("../buildpack.toml")
	Expect(err).NotTo(HaveOccurred())

	_, err = toml.NewDecoder(file).Decode(&settings.BuildpackInfo)
	Expect(err).NotTo(HaveOccurred())
	Expect(file.Close()).To(Succeed())

	root, err := filepath.Abs("./..")
	Expect(err).ToNot(HaveOccurred())

	buildpackStore := occam.NewBuildpackStore()

	libpakBuildpackStore := occam.NewBuildpackStore().WithPackager(packagers.NewLibpak())

	settings.Buildpacks.DotnetExecute.Online, err = buildpackStore.Get.
		WithVersion("1.2.3").
		Execute(root)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.ICU.Online, err = buildpackStore.Get.
		Execute(settings.Config.ICU)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.DotnetCoreSDK.Online, err = buildpackStore.Get.
		Execute(settings.Config.DotnetCoreSDK)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.DotnetCoreASPNetRuntime.Online, err = buildpackStore.Get.
		Execute(settings.Config.DotnetCoreASPNetRuntime)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.DotnetPublish.Online, err = buildpackStore.Get.
		Execute(settings.Config.DotnetPublish)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.NodeEngine.Online, err = buildpackStore.Get.
		Execute(settings.Config.NodeEngine)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.Watchexec.Online, err = libpakBuildpackStore.Get.
		Execute(settings.Config.Watchexec)
	Expect(err).ToNot(HaveOccurred())

	settings.Buildpacks.Vsdbg.Online, err = buildpackStore.Get.
		Execute(settings.Config.Vsdbg)
	Expect(err).ToNot(HaveOccurred())

	publish := func(sdkImage, project string, args ...string) string {
		path, err := dotnetPublish(sdkImage, filepath.Join("testdata", project), args...)
		Expect(err).NotTo(HaveOccurred())
		t.Cleanup(func() { Expect(os.RemoveAll(path)).To(Succeed()) })
		return path
	}

	// See the README.md in each of these testdata directories for how the apps
	// were generated.
	settings.Apps.FrameworkDependentDeployment10 = publish(
		"mcr.microsoft.com/dotnet/sdk:10.0", "source_10",
		"--self-contained", "false",
		"--property:UseAppHost=false",
	)

	settings.Apps.FrameworkDependentExecutable10 = publish(
		"mcr.microsoft.com/dotnet/sdk:10.0", "source_10",
		"--self-contained", "false",
		"--runtime", linuxRuntimeIdentifier(),
	)

	settings.Apps.FrameworkDependentExecutable11 = publish(
		"mcr.microsoft.com/dotnet/sdk:11.0-preview", "source_11",
		"--self-contained", "false",
		"--runtime", linuxRuntimeIdentifier(),
	)

	settings.Apps.SelfContained10 = publish(
		"mcr.microsoft.com/dotnet/sdk:10.0", "webapp_10",
		"--self-contained", "true",
		"--runtime", linuxRuntimeIdentifier(),
	)

	SetDefaultEventuallyTimeout(10 * time.Second)

	suite := spec.New("Integration", spec.Report(report.Terminal{}), spec.Parallel())
	suite("FrameworkDependentDeployment", testFrameworkDependentDeployment)
	suite("FrameworkDependentExecutable", testFrameworkDependentExecutable)
	suite("Logging", testLogging)
	suite("NodeApp", testNodeApp)
	suite("SelfContainedExecutable", testSelfContainedExecutable)
	suite("SourceApp", testSourceApp)
	suite.Run(t)
}
