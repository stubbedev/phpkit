<?php
namespace Growth;

class A
{
    public int $n = 0;

    public function g(): ?A { return rand(0, 1) ? $this : null; }

    public static function made(mixed $v): ?A { return $v ? new self : null; }
}

$l = [rand(0, 9), rand(0, 9)];
$i = rand(0, 9);
/* repeated */
