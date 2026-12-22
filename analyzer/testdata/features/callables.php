<?php

namespace Features\Callables;

use function PHPStan\dumpType;

class Service
{
    public function run(int $x): string
    {
        return (string) $x;
    }

    public static function make(string $name = 'a'): self
    {
        return new self();
    }

    private function hidden(): int
    {
        return 1;
    }

    public function own(): \Closure
    {
        dumpType($this->hidden(...));

        return $this->run(...);
    }
}

/** @param callable(int): string $c */
function takes(callable $c): void
{
}

function add(int $a, int ...$rest): int
{
    return $a + array_sum($rest);
}

function types(Service $s, callable $any, string $name): void
{
    dumpType(strlen(...));
    dumpType(add(...));
    dumpType($s->run(...));
    dumpType((add(...))(1, 2));
    dumpType(($s->run(...))(5));
    dumpType((Service::make(...))());
    dumpType($name(...));
    dumpType((new class { public function __invoke(int $a): bool { return true; } })(...));
}

function errors(Service $s): void
{
    missing(...);
    $s->missing(...);
    Service::missing(...);
    $s->hidden(...);
    Service::run(...);
    Missing::x(...);
    (strlen(...))(5);
    (strlen(...))();
    (add(...))('x');
    takes($s->run(...));
    takes(Service::make(...));
    takes(strlen(...));
    $n = 5;
    $n(...);
    strlen(...);
}

function calledResults(callable $c, mixed $any, \Closure $closure): void
{
    dumpType(strlen('abc'));
    dumpType(strlen(''));
    dumpType($c());
    dumpType($closure());
    dumpType($any());
    dumpType(Service::make(...));
    $pure = strlen(...);
    $pure('a');
    strlen(...)('a');
    (fn (): int => 1)();
    (function (): void { echo 1; })();
}

function calledByName(string $s): void
{
    'strlen'($s);
    'date'('Y');
    'strlen'(rand());
    $name = 'strtoupper';
    $name($s);
}

/** @param (callable(int): bool)|null $c */
function calledUnion(?callable $c, \Closure|callable $plain): void
{
    $c ??= fn ($v): bool => (bool) $v;
    dumpType($c(1));
    dumpType($plain(1));
}
