<?php
namespace LambdaThrows;
function closures(): void
{
    array_map(static fn (int $x): int => throw new \TypeError(), [1]);
    array_map(static function (int $x): int { try { throw new \TypeError(); } catch (\TypeError) { return 1; } }, [1]);
}
final class Hooked
{
    public int $x = 1 {
        /** @throws \Error */
        get { if ($this->x > 1) { throw new \Error(); } return $this->x; }
        set { if ($value > 1) { throw new \Error(); } $this->x = $value; }
    }
}
function hooks(Hooked $h): void
{
    echo $h->x;
    $h->x = 1;
}
new class { public function __construct() { throw new \TypeError(); } };
