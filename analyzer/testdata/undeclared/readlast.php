<?php
namespace ReadLast;
function joined(string $s): string { $x = $k . ($k = $s); return $x; }
function added(): int { $n = 1; return $n + ++$n; }
function addedAfter(): int { $n = 1; return $n + $n++; }
function chained(): int { $n = 1; return $n + $n + $n++; }
function compared(): bool { return $n < ($n = 5); }
function replaced(string $s): string { $k = 'old'; return $k . ($k = $s . '!'); }
function either(string $s): bool { return $k xor ($k = $s); }
function container(): string { return $a[($a = ['x' => 'y']) === [] ? 'z' : 'x']; }
function object(): bool { return $o instanceof (($o = new \ArrayObject())::class); }
function readFirst(string $s): string { $x = $k . 'a' . ($k = $s); return $x; }
function readInList(string $s): array { return [$k, $k = $s]; }
function decided(string $s): bool { return $k && ($k = $s); }
function itemOfNamed(): array { ${$n = 'made'}[$n] = 1; return $made; }
function appendedToNamed(): array { ${'made'}[] = 1; return $made; }
function joinedToNamed(): string { ${'made'} .= 'x'; return $made; }
echo json_encode([joined('s'), added(), addedAfter(), chained(), compared(), replaced('s'), either('s'), container(), object(), readFirst('s'), readInList('s'), decided('s'), itemOfNamed(), appendedToNamed(), joinedToNamed()]), "\n";
