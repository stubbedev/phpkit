<?php

namespace Hiddencallables;

final class Hidden
{
    private function p(): void
    {
    }
    protected function q(): void
    {
    }
    public function r(): void
    {
    }
    public function inside(): void
    {
        if (is_callable([$this, 'p'])) {
            echo "inside p\n";
        }
    }
}

final class Magic
{
    /** @param array<mixed> $a */
    public function __call(string $n, array $a): mixed
    {
        return 1;
    }
}

final class Plain
{
}

enum Suit
{
    case A;
}

class Base
{
    private function own(): void
    {
    }
}

class Child extends Base
{
}

function f(Hidden $h, Magic $m, Plain $p, Suit $s, Child $c): void
{
    if (is_callable([$h, 'p'])) {
        echo "p\n";
    }
    if (is_callable([$h, 'q'])) {
        echo "q\n";
    }
    if (is_callable([$h, 'r'])) {
        echo "r\n";
    }
    if (is_callable([$m, 'any'])) {
        echo "magic\n";
    }
    if (is_callable([$p, 'any'])) {
        echo "plain\n";
    }
    if (method_exists($h, 'p')) {
        echo "exists p\n";
    }
    if (method_exists($m, 'any')) {
        echo "exists magic\n";
    }
    if (method_exists($s, 'nope')) {
        echo "exists nope\n";
    }
    if (method_exists($c, 'own')) {
        echo "exists own\n";
    }
    if (method_exists(Child::class, 'own')) {
        echo "exists own by name\n";
    }
}
