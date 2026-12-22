<?php

namespace Rules\Names;

final class Text
{
    public function __toString(): string
    {
        return 'text';
    }
}

final class Plain
{
}

/** @property int $magic */
class Holder
{
    /** @var int */
    public static $count = 0;

    /** @var int */
    public $value = 0;

    public static function make(): int
    {
        return 1;
    }

    public function run(): int
    {
        return 1;
    }

    /** @return mixed */
    public function __get(string $name)
    {
        return $name;
    }
}

/** @return mixed */
function anything()
{
    return 1;
}

function properties(Holder $h, int $i, float $f, bool $b, ?string $s, Text $t, Plain $p): void
{
    echo $h->{$i};
    echo $h->{$f};
    echo $h->{$b};
    echo $h->{$s};
    echo $h->{$t};
    echo $h->{$p};
    echo $h->{[1]};
    echo $h->{anything()};
    echo $h?->{$p};
    $h->{$p} = 1;
    $h->{$p} += 1;
    unset($h->{$p});
    echo isset($h->{$p}) ? 1 : 2;
    echo $h->{$p} ?? 1;
    $r = &$h->{$p};
    echo $r;
}

/** @param array{string, int}|int $u */
function unions(Holder $h, string|int $si, string|Plain $sp, $u, ?Plain $np, callable $c): void
{
    echo $h->{$si};
    echo $h->{$sp};
    echo $h->{$u};
    echo $h->{$np};
    echo $h->{$c};
    echo $h->$si();
    echo $h->$c();
}

function methods(Holder $h, int $i, float $f, ?string $s, Text $t, Plain $p, string $ok): void
{
    echo $h->$i();
    echo $h->$f();
    echo $h->$s();
    echo $h->$t();
    echo $h->$p();
    echo $h->$ok();
    echo $h->{anything()}();
    echo Holder::$i();
    echo Holder::$s();
    echo Holder::$t();
    echo Holder::{$p}();
    echo Holder::{$ok}();
    echo $h::$i();
    echo $h->{1}();
    echo $h?->$i();
}

function statics(Holder $h, int $i, ?string $s, Text $t, Plain $p): void
{
    echo Holder::$$i;
    echo Holder::$$s;
    echo Holder::$$t;
    echo Holder::$$p;
    echo $h::$$p;
    Holder::$$p = 1;
}

function variables(int $i, ?string $s, Text $t, Plain $p): void
{
    echo $$i;
    echo $$s;
    echo $$t;
    echo $$p;
    $$p = 1;
    $$p += 1;
    echo isset($$p) ? 1 : 2;
    unset($$p);
    echo ${[1]};
}

/** @param Plain|\stdClass $u */
function manyReceivers(object $o, $u, Plain $p): void
{
    echo $o->$p;
    echo $u->$p;
    echo $o->$p();
}
