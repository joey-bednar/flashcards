# OSTEP: Virtualization

Q: What does the TLB cache?
A: Recent virtual-to-physical page translations, so most memory accesses skip the page table walk.

Q: What is a context switch?
A: The OS saves the registers of the running process and restores those of another, so the CPU resumes the second process.
