<?php
namespace Agreed\Switchedclasses;
abstract class Node { public function __get(string $n): mixed { throw new \InvalidArgumentException($n); } }
class Typed extends Node { public string $type = ''; }
final class Pattern extends Node { public function pattern(): string { return ''; } }
function named(Node $c): mixed
{
    switch ($c::class) {
        case Typed::class:
            return $c->type;
        case Pattern::class:
            return $c->pattern();
    }
    \Agreed\shown($c);
    return $c;
}
function called(Node $c): mixed
{
    switch (get_class($c)) {
        case Typed::class:
            return $c->type;
        case Pattern::class:
            return $c->pattern();
        default:
            return $c->pattern();
    }
}
function either(Node $c): mixed
{
    switch ($c::class) {
        case Typed::class:
        case Pattern::class:
            \Agreed\shown($c);
            return $c->pattern();
    }
    return null;
}
function replaced(Node $c): void
{
    switch ($c::class) {
        case Typed::class:
            $c = 1;
            break;
        case Pattern::class:
            break;
        default:
            return;
    }
    \Agreed\shown($c);
}
function typed(int|string|bool $v): void
{
    switch (gettype($v)) {
        case 'integer':
            \Agreed\shown($v);
            break;
        case 'string':
            \Agreed\shown($v);
            break;
        default:
            \Agreed\shown($v);
    }
}
function loose(int|string|null $v): void
{
    switch (gettype($v)) {
        case 0:
            \Agreed\shown($v);
            break;
        case true:
            \Agreed\shown($v);
    }
}
