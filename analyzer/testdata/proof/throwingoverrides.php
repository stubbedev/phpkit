<?php
namespace ThrowingOverrides;
interface Runs { public function run(): void; }
interface Declares { /** @throws \RuntimeException */ public function run(): void; }
final class RunsBadly implements Runs { /** @throws \RuntimeException */ public function run(): void { throw new \RuntimeException('x'); } }
final class RunsError implements Runs { public function run(): void { throw new \ValueError('x'); } }
final class RunsDeclaredError implements Runs { /** @throws \ValueError */ public function run(): void { throw new \ValueError('x'); } }
final class RunsFine implements Declares { /** @throws \UnexpectedValueException */ public function run(): void { throw new \UnexpectedValueException('x'); } }
final class RunsBoth implements Declares, Runs { /** @throws \UnexpectedValueException */ public function run(): void { throw new \UnexpectedValueException('x'); } }
final class Inherits implements Declares { public function run(): void { throw new \RuntimeException('x'); } }
trait Runner { /** @throws \RuntimeException */ public function run(): void { throw new \RuntimeException('x'); } }
final class ByTrait implements Runs { use Runner; }
class Base { /** @throws \LogicException */ public function run(): void { throw new \LogicException('x'); } }
final class ByParent extends Base implements Runs {}
function runs(Runs $r): void { $r->run(); }
final class Counts implements \Countable { /** @throws \LogicException */ public function count(): int { throw new \LogicException('x'); } }
function counts(\Countable $c): int { return count($c); }
/** @implements \Iterator<int, int> */
final class Iterates implements \Iterator { 
 public function valid(): bool { return true; } public function next(): void {} public function key(): int { return 1; } public function rewind(): void {}
 /** @throws \LogicException */ public function current(): int { throw new \LogicException('x'); } }
/** @param \Traversable<int> $c */
function iterates(\Traversable $c): int { foreach ($c as $x) { return $x; } return 1; }
