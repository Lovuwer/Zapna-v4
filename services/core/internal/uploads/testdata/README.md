# V2-029 file-processing fixtures

Tests construct their CSV, XLSX, image, and archive fixtures in memory so no
customer-derived file can enter the repository. The real clamd contract test
uses the public EICAR anti-malware test string and synthetic repeated bytes; it
never stores a live malware sample or raw provider response as an artifact.

The evidence compose profile deliberately uses small clamd limits to exercise
limit-alert behavior cheaply. Production limit declarations are validated
separately against 160 MiB scan size, 40 MiB file size, recursion 8, 5000
files, and `AlertExceedsMax yes`.
