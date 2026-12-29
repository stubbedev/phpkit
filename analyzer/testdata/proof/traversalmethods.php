<?php
namespace TraversalMethods;
/** @implements \Iterator<int, int> */
final class I implements \Iterator { private int $n = 0;
 /** @throws \LogicException */ public function current(): int { throw new \LogicException(); }
 /** @throws \DomainException */ public function key(): int { throw new \DomainException(); }
 public function next(): void { $this->n++; } public function rewind(): void { $this->n = 0; } public function valid(): bool { return $this->n < 2; } }
/** @return array<int, int> */
function a1(I $i): array { return iterator_to_array($i); }
/** @return array<int, int> */
function a2(I $i): array { return iterator_to_array($i, false); }
function a3(I $i): int { return iterator_count($i); }
/** @return array<int, int> */
function a4(I $i): array { return [...$i]; }
function a5(I $i): void { foreach ($i as $x) { echo $x; } }
function a6(I $i): int { return max(1, ...$i); }
