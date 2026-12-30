<?php
namespace Followed;

/** @param \Generator<int, int> $g */
function second(\Generator $g, int $n): void { third($g, $n); }

/** @param \Generator<int, int> $g */
function around(\Generator $g, int $n): void { if ($n > 0) { back($g, $n - 1); } }

function handing(Walks $w, \Generator $g): void { $w->walks($g); }

function odd(int $n): int { return $n > 0 ? even($n - 1) : 1; }
