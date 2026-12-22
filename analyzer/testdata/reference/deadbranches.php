<?php
namespace Deadbranches;
use function PHPStan\dumpType;
class Cmd { function getName(): ?string { return null; } }
interface Loader { public function get(string $n): Cmd; }
class App {
 private ?Loader $loader = null;
 /** @param non-empty-array<Cmd>|null $x
  * @param array<string, Cmd> $y */
 function f(mixed $n, $x, Cmd $c, array $y, string $s): void {
  if (!$c instanceof Cmd) { $this->loader->get('a'); dumpType($c); }
  if (!$x[$n] instanceof Cmd) { $this->loader->get('b'); dumpType($x); dumpType($x[$n]); $x[$n] = $c; dumpType($x); }
  dumpType($x);
  if (!$y[$s] instanceof Cmd) { $this->loader->get('d'); dumpType($y); }
  if (!$y['a'] instanceof Cmd) { $this->loader->get('d'); dumpType($y); }
 }
 function g(array $names, array $z): void {
  array_map(function ($n) use (&$x) { dumpType($x); if (!$x[$n] instanceof Cmd) { $this->loader->get('e'); dumpType($x); $x[$n] = new Cmd; } dumpType($x); }, $names);
  if (count($names) > 1) { $w = $z; }
  array_map(function ($n) use (&$w) { dumpType($w); if (!$w[$n] instanceof Cmd) { $this->loader->get('e'); dumpType($w); $w[$n] = new Cmd; } dumpType($w); }, $names);
 }
}
