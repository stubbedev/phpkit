<?php

namespace Features\Pipes;

use function PHPStan\dumpType;

class Money
{
    public function __construct(public readonly int $amount, public string $currency = 'a', private int $secret = 1)
    {
    }

    public function with(int $amount): static
    {

        return clone($this, ['amount' => $amount, 'secret' => 2]);
    }

    public static function parse(string $s): self
    {
        return new self((int) $s);
    }

    public function add(int $x): int
    {
        return $this->amount + $x;
    }
}

function pipes(string $s, Money $m, callable $c, ?string $n): void
{
    dumpType($s |> strlen(...));
    dumpType($s |> trim(...) |> strlen(...));
    dumpType($s |> Money::parse(...));
    dumpType(5 |> $m->add(...));
    dumpType($s |> 'strlen');
    dumpType($s |> [Money::class, 'parse']);
    dumpType([1, 2] |> array_values(...));
    dumpType('abc' |> strtoupper(...));
}

function pipeErrors(string $s, Money $m, int $i, ?string $n): void
{
    $a = $i |> strlen(...);
    $a = $s |> missing(...);
    $a = $s |> str_replace(...);
    $a = $s |> $m->add(...);
    $a = $n |> strlen(...);
    $a = $s |> fclose(...);
    $a = $s |> (function (string &$x) { return $x; });
    $a = $s |> (fn () => 1);
}
