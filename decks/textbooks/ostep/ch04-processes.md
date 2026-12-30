# OSTEP -- Chapter 4: The Abstraction: The Process
# Source: https://pages.cs.wisc.edu/~remzi/OSTEP/cpu-intro.pdf

Q: What is a process?
A: The OS's abstraction of a running program. The program itself is lifeless: a bunch of instructions (and maybe some static data) sitting on disk. The OS turns those bytes into a running process.

Q: What is the crux of the problem in OSTEP's chapter on processes?
A: How to provide the illusion of many CPUs: with only a few physical CPUs, how can the OS give the illusion of a nearly endless supply of them?

Q: How does the OS create the illusion of many CPUs, and what does it cost?
A: By virtualizing the CPU with time sharing: it runs one process, stops it, runs another, and so on. Users can run as many concurrent processes as they like, but each runs more slowly, since the CPU(s) must be shared.

Q: What is the difference between time sharing and space sharing? Give an example of each.
A: Time sharing lets one entity use a resource for a little while, then another, and so on (e.g. the CPU or a network link). Space sharing divides a resource (in space) among those who want it (e.g. disk space: once a block is assigned to a file, it isn't given to another file until the original is deleted).

Q: In OSTEP's terms, what are mechanisms and policies? Give an example of each.
A: Mechanisms are low-level methods or protocols that implement a needed piece of functionality, e.g. a context switch. Policies are algorithms for making decisions within the OS, e.g. a scheduling policy that decides which process to run next.

Q: What question does a mechanism answer, what question does a policy answer, and why keep them separate?
A: A mechanism answers a "how" question (how does the OS perform a context switch?). A policy answers a "which" question (which process should run right now?). Separating them lets you change policies without rethinking the mechanism, a form of modularity.

Q: What information might a scheduling policy use to make its decision?
A:
- Historical information (e.g. which program has run more over the last minute)
- Workload knowledge (e.g. what types of programs are run)
- Performance metrics (e.g. is the system optimizing for interactive performance or throughput?)

Q: What is a process's machine state?
A: What the program can read or update while it runs: the parts of the machine that matter to its execution at a given time. It consists of:
- Its memory (address space)
- Registers
- I/O information (e.g. the list of files it has open)

Q: What is a process's address space?
A: The memory the process can address. It holds the program's instructions and the data it reads and writes.

Q: Which special registers are part of a process's machine state, and what do they do?
A:
- Program counter (PC), or instruction pointer (IP): which instruction runs next
- Stack pointer and frame pointer: manage the stack of function parameters, local variables, and return addresses

Q: What five kinds of calls does OSTEP say any OS process API must include?
A:
- Create: make a new process (e.g. typing a command into a shell, or double-clicking an app icon)
- Destroy: forcefully kill a process, e.g. a runaway one
- Wait: wait for a process to stop running
- Miscellaneous control: e.g. suspend a process and later resume it
- Status: get information about a process, e.g. how long it has run or what state it's in

Q: What is the first thing the OS must do to turn a program into a process?
A: Load its code and any static data (e.g. initialized variables) from disk into memory, into the process's address space. Programs sit on disk (or flash-based SSDs) in some kind of executable format.

Q: What is the difference between eager and lazy loading?
A: Eager loading (early or simple OSes) loads the whole program into memory before running it. Lazy loading (modern OSes) loads pieces of code or data only as they are needed during execution, which relies on paging and swapping.

Q: After loading code and static data, what else does the OS do before starting a process?
A:
1. Allocates the run-time stack and initializes it with arguments, i.e. `main()`'s `argc` and `argv`
2. May allocate some memory for the heap
3. Does other initialization, especially for I/O (e.g. setting up file descriptors)
4. Starts the program running at its entry point, `main()`, transferring control of the CPU to the new process

Q: What are the stack and the heap used for in a C program?
A: The stack holds local variables, function parameters, and return addresses. The heap holds explicitly requested, dynamically allocated data (`malloc()` to request, `free()` to release), used for structures like linked lists, hash tables, and trees. The heap starts small, and the OS may give the process more memory as `malloc()` calls need it.

Q: Which file descriptors does each process have open by default in UNIX systems?
A: Three: standard input, standard output, and standard error. They let programs easily read input from the terminal and print output to the screen.

Q: What are the three process states in OSTEP's simplified view?
A:
- Running: executing instructions on a processor
- Ready: ready to run, but the OS has chosen not to run it right now
- Blocked: it has performed some operation (e.g. an I/O request to disk) that makes it not ready to run until some other event takes place

Q: What are the transitions between the running, ready, and blocked states?
A:
- Ready to running: scheduled
- Running to ready: descheduled
- Running to blocked: I/O initiated
- Blocked to ready: I/O done (it may then be scheduled again right away, if the OS decides)

Ready and running are moved between at the OS's discretion.

Q: Two processes each run 4 CPU-only time steps and do no I/O. Process0 goes first. Trace their states.
A:
```
Time  Process0  Process1
1     Running   Ready
2     Running   Ready
3     Running   Ready
4     Running   Ready     <- Process0 done
5     -         Running
6     -         Running
7     -         Running
8     -         Running   <- Process1 done
```

Q: Process0 initiates an I/O after 3 time steps. What happens to it and to Process1?
A: Process0 becomes blocked, so the OS runs Process1 while the I/O is in progress. When the I/O completes, Process0 moves to ready, not straight to running. Process1 keeps running until it finishes, then Process0 runs to completion.

Q: In OSTEP's two-process I/O example, what two decisions did the OS make, and which part of the OS makes them?
A: It ran Process1 while Process0 waited on I/O, which improves resource utilization by keeping the CPU busy. It also didn't switch back to Process0 when its I/O completed, which may or may not be a good choice. The OS scheduler makes these decisions.

Q: What is the process list?
A: A key OS data structure (also called the task list) that tracks every process in the system, e.g. which are ready, which one is running, and which are blocked. When an I/O event completes, the OS uses it to wake the correct blocked process and make it ready again.

Q: What is a Process Control Block (PCB)?
A: The structure that stores information about one process: an entry in the process list. It is also called a process descriptor.

Q: What is the register context, and how is it used?
A: The saved contents of a stopped process's registers. When a process stops, its registers are saved to this memory location. Restoring them to the physical registers lets the OS resume the process. This technique is called a context switch.

Q: What states does xv6 define for a process?
A:
```c
enum proc_state { UNUSED, EMBRYO, SLEEPING,
                  RUNNABLE, RUNNING, ZOMBIE };
```

Q: Name some fields xv6's `struct proc` tracks for each process.
A:
- Memory: start of process memory (`mem`) and its size (`sz`)
- Bottom of the kernel stack for the process (`kstack`)
- Process state (`state`), process ID (`pid`), and parent process (`parent`)
- What it's sleeping on (`chan`), and whether it has been killed (`killed`)
- Open files (`ofile`) and current directory (`cwd`)
- Register context (`context`) and the trap frame for the current interrupt (`tf`)

Q: Besides running, ready, and blocked, what other states can a process be in?
A: An initial state, while it is being created, and a final state, where it has exited but hasn't been cleaned up yet. In UNIX-based systems, the final state is called the zombie state.

Q: Why does the zombie state exist?
A: So the parent that created the process can examine its return code to see whether it succeeded (in UNIX, usually zero for success and non-zero otherwise). The parent then makes one final call, e.g. `wait()`, to wait for the child to complete and tell the OS it can clean up the dead process's data structures.

Q: In OSTEP's `process-run.py` simulator, what is the difference between `-S SWITCH_ON_END` and `-S SWITCH_ON_IO`?
A: With `SWITCH_ON_END`, the system won't switch to another process while one is doing I/O: it waits until that process is completely finished. With `SWITCH_ON_IO`, it switches to another process whenever one is waiting for I/O, keeping the CPU busy.

Q: In OSTEP's `process-run.py` simulator, what is the difference between `-I IO_RUN_LATER` and `-I IO_RUN_IMMEDIATE`?
A: When an I/O completes, `IO_RUN_LATER` keeps running whatever was running, so the process that issued the I/O waits. `IO_RUN_IMMEDIATE` runs the process that issued the I/O right away. That can be a good idea because a process that just did I/O is likely to issue another one soon, so it gets the I/O going while others use the CPU.
