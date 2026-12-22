<?php

namespace App\Conditions;

trait Reads
{
    private ?string $name = null;
    public function read(): string { return $this->name ?: 'x'; }
}

function anonymous(): string
{
    $o = new class { use Reads; };
    return $o->read();
}

abstract class Known { public function run(int $count): void {} }

final class Child extends Known
{
    public function run(int $number): void {}
}

/** @param array<int>|null $list
 * @param class-string|null $class */
function conditions(?string $text, ?int $count, ?array $list, ?object $o, ?bool $flag, int $n, string|false $f, ?string $class, int|string $id): int
{
    if ($text) { return 1; }
    if (!$count) { return 2; }
    if ($list && $flag) { return 3; }
    if ($o) { return 4; }
    if ($flag) { return 5; }
    if ($n) { return 6; }
    while ($f) { return 7; }
    if ($class) { return 8; }
    if ($id) { return 9; }
    if ($n && $f) { return 10; }
    return empty($text) ? 1 : 2;
}

class Titled
{
    private ?string $title = null;
}

function rebound(Titled $titled): int
{
    [$title] = \Closure::bind(fn () => [$this->title], $titled, Titled::class)();
    $alone = \Closure::bind(fn () => $this->title, $titled, Titled::class)();
    $own = (fn (): ?string => $titled::class === Titled::class ? null : 'a')();
    if ($title) {
        return 1;
    }
    if ($alone) {
        return 2;
    }

    return $own ? 3 : 4;
}
