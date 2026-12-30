<?php
namespace Followed;

/** @return \Generator<int, int> */
function numbers(): \Generator { yield 1; yield 2; }

function first(int $n): int { $g = numbers(); second($g, $n); foreach ($g as $v) { $n += $v; } return $n; }

function turning(int $n): int { $g = numbers(); around($g, $n); foreach ($g as $v) { $n = $v; } return $n; }

function handed(int $n): int { $g = numbers(); handing(new Walks, $g); foreach ($g as $v) { $n = $v; } return $n; }

final class Runs extends Walks
{
    public function run(int $n): int { $g = numbers(); $this->walks($g); return $this->sums($g) + odd($n); }
}
