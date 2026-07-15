package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// docker 				run image <cmd> <params>
// go run main.go run

/**
KNOWLEDGE NOTES

- Big 3: namespace, chroot (ch=change), cgroup (c=control)
- ps get data from /proc
- If namespaces are about isolating what a process can see (like hostnames or PIDs), chroot is about isolating where a process can look on the hard drive.
*/

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func cg() {
	cgroups := "/sys/fs/cgroup/"
	containerGroup := filepath.Join(cgroups, "sena")
	err := os.Mkdir(containerGroup, 0755)

	if err != nil && !os.IsExist(err) {
		panic(err)
	}

	must(os.WriteFile(filepath.Join(containerGroup, "pids.max"), []byte("20"), 0700))
	// Remove the new cgroup in place after the container exits
	must(os.WriteFile(filepath.Join(containerGroup, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700))
}

func run() {
	fmt.Printf("Running %v as %d\n",os.Args[2:], os.Getpid())

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// namespacing
	cmd.SysProcAttr = &syscall.SysProcAttr {
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS, // turn off mount recursively shared by default
	}

	// cloning happens at Run()
	if err := cmd.Run(); err != nil { 
		panic(err)
	}
}

func child() {
	fmt.Printf("Running %v as %d\n",os.Args[2:], os.Getpid())

	must(syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, ""))

	cg()
	syscall.Sethostname([]byte("container"))

	syscall.Chroot("/vagrant/ubuntu-fs")
	syscall.Chdir("/")

	syscall.Mount("proc", "proc", "proc", 0, "")

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil { 
		panic(err)
	}

	syscall.Unmount("/proc", 0)
}

func main() {
	switch os.Args[1] {
	case "run":
			run()
	case "child":
			child()
	default:
		panic("bad command")
	}
}
