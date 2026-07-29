package builder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/bytedance/gopkg/util/logger"
)

func IsWindows() bool {
	return runtime.GOOS == "windows"
}

func BuildCommand(baseCommand string) string {
	if IsWindows() {
		return baseCommand + ".cmd"
	}
	return baseCommand
}

func ExecuteCommand(workingDir string, command string, timeoutSeconds int) (success bool, output string) {
	logger.Infof("在目录 %s 中执行命令: %s", workingDir, command)

	var cmd *exec.Cmd
	if IsWindows() {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	cmd.Dir = workingDir

	var outputBuilder strings.Builder
	cmd.Stdout = &outputBuilder
	cmd.Stderr = &outputBuilder

	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()

	select {
	case err := <-done:
		cmdOutput := outputBuilder.String()
		if err != nil {
			logger.Errorf("执行命令失败: %s, 错误信息: %v, 输出: %s", command, err, cmdOutput)
			return false, cmdOutput
		}
		if cmd.ProcessState.ExitCode() == 0 {
			logger.Infof("命令执行成功: %s", command)
			return true, cmdOutput
		}
		logger.Errorf("命令执行失败，退出码: %d, 输出: %s", cmd.ProcessState.ExitCode(), cmdOutput)
		return false, cmdOutput
	case <-time.After(time.Duration(timeoutSeconds) * time.Second):
		cmdOutput := outputBuilder.String()
		logger.Errorf("命令执行超时（%d秒），强制终止进程, 已收集输出", timeoutSeconds)
		_ = cmd.Process.Kill()
		return false, cmdOutput + "\n[构建超时]"
	}
}

func ExecuteNpmInstall(projectDir string) (bool, string) {
	logger.Info("执行 npm install...")
	command := fmt.Sprintf("%s install", BuildCommand("npm"))
	success, output := ExecuteCommand(projectDir, command, 300)
	if !success {
		return false, "npm install 失败:\n" + output
	}
	return true, output
}

func ExecuteNpmBuild(projectDir string) (bool, string) {
	logger.Info("执行 npm run build...")
	command := fmt.Sprintf("%s run build", BuildCommand("npm"))
	success, output := ExecuteCommand(projectDir, command, 180)
	if !success {
		return false, "npm run build 失败:\n" + output
	}
	return true, output
}

// BuildProject 构建 Vue 项目，返回成功标志和错误信息
func BuildProject(projectPath string) (bool, string) {
	projectDir, err := os.Open(projectPath)
	if err != nil {
		msg := fmt.Sprintf("项目目录不存在: %s", projectPath)
		logger.Error(msg)
		return false, msg
	}
	defer projectDir.Close()

	projectInfo, err := projectDir.Stat()
	if err != nil || !projectInfo.IsDir() {
		msg := fmt.Sprintf("项目目录不存在: %s", projectPath)
		logger.Error(msg)
		return false, msg
	}

	packageJson := filepath.Join(projectPath, "package.json")
	if _, err := os.Stat(packageJson); os.IsNotExist(err) {
		msg := fmt.Sprintf("package.json 文件不存在: %s", packageJson)
		logger.Error(msg)
		return false, msg
	}

	logger.Infof("开始构建 Vue 项目: %s", projectPath)

	if success, output := ExecuteNpmInstall(projectPath); !success {
		logger.Error("npm install 执行失败")
		return false, output
	}

	if success, output := ExecuteNpmBuild(projectPath); !success {
		logger.Error("npm run build 执行失败")
		return false, output
	}

	distDir := filepath.Join(projectPath, "dist")
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		msg := fmt.Sprintf("构建完成但 dist 目录未生成: %s", distDir)
		logger.Error(msg)
		return false, msg
	}

	logger.Infof("Vue 项目构建成功，dist 目录: %s", distDir)
	return true, ""
}
