<?php
namespace Growth;

class Failure extends \Exception {}

class A
{
    public ?A $h = null;
    public ?string $s = null;
    public int $n = 0;
    public ?A $q = null;

    public function g(): ?A { return $this->h; }

    public static function made(mixed $v): ?A { return $v ? new self : null; }

    /** @phpstan-assert string $v */
    public static function s(mixed $v): void { if (!is_string($v)) { throw new Failure; } }

    /** @phpstan-assert-if-true string $v */
    public static function t(mixed $v): bool { return is_string($v); }

    /**
     * @param list<int|string> $l
     * @param array<string, mixed> $a
     */
    public function f(?A $o, ?A $p, int $i, mixed $m, ?string $z, array $l, array $a, bool $b, bool $c): mixed
    {
        $t = 0;
        /* repeated */
        return [$m, $t];
    }
}
