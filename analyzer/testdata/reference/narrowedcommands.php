<?php
namespace Narrowedcommands;
use function PHPStan\dumpType;
class Cmd { function getName(): ?string { return null; } }
interface Loader { /** @return string[] */ public function getNames(): array; public function get(string $n): Cmd; }
class App {
 private array $commands = [];
 private ?Loader $loader = null;
 function f(array $names): void {
  if (count($names) > 1) {
  $x = $this->loader ? array_merge(array_flip($this->loader->getNames()), $this->commands) : $this->commands;
  dumpType($x);
  array_filter($names, function ($n) use (&$x, &$al) {
    dumpType($x); dumpType($x[$n]);
    if (!$x[$n] instanceof Cmd) { dumpType($x); $x[$n] = $this->loader->get($n); dumpType($x); }
    dumpType($x);
    $name = $x[$n]->getName(); $al[$n] = $name; return true;
  });
  dumpType($x);
  }
  if (count($names) > 1) {
  array_map(function ($n) use (&$x) {
    dumpType($x); dumpType($x[$n]);
    if (!$x[$n] instanceof Cmd) { $x[$n] = $this->loader->get($n); }
    dumpType($x);
    return $x[$n]->getName();
  }, $names);
  }
 }
 function g(array $names): void {
  if (count($names) > 1) { $x = $this->commands; }
  array_map(function ($n) use (&$x) { dumpType($x); if (!$x[$n] instanceof Cmd) { $x[$n] = new Cmd; } dumpType($x); }, $names);
  dumpType($x);
 }
 function h(array $names): void {
  if (count($names) > 1) { $x = $this->commands; }
  array_map(function ($n) use (&$x) { dumpType($x); $x[$n] = new Cmd; dumpType($x); }, $names);
  dumpType($x);
 }
 function i(array $names): void {
  $x = $this->commands;
  array_map(function ($n) use (&$x) { dumpType($x); $x[$n] = new Cmd; dumpType($x); }, $names);
  dumpType($x);
 }
}
