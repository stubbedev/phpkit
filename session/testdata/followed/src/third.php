<?php
namespace Followed;

/** @param \Generator<int, int> $g */
function third(\Generator $g, int $n): void { echo $n; }

/** @param \Generator<int, int> $g */
function back(\Generator $g, int $n): void { around($g, $n); }

function even(int $n): int { return $n > 0 ? odd($n - 1) : 0; }

class Walks
{
    /** @param \Generator<int, int> $g */
    public function walks(\Generator $g): void { echo 1; }

    /** @param \Generator<int, int> $g */
    public function sums(\Generator $g): int { return iterator_count($g); }
}
