<?php

namespace App\Implicit;

function run(Box $b, Open $o, ?Box $n, Box|Point $u, Marked $m): void
{
    Box::value();
    $b->get();
    $b->twice();
    Box::viaStatic();
    Box::lower('A');
    Box::useFn();
    Box::half(3);
    Box::divided(3);
    Box::matched(3);
    Box::counted([]);
    Box::made();
    $b->itself();
    $b->fluent();
    $b->write(1);
    Box::thrown();
    Box::recursive(1);
    Box::echoed();
    Box::joined(new Stringy());
    Box::cast(1);
    Box::interpolated(1);
    $b->viaHidden();
    Box::first([1, 2]);
    Box::caught();
    Box::closed();
    helper();
    counter();
    new Point(1);
    new Assigned(1);
    new Echoed();
    $o->get();
    Open::sget();
    Open::late();
    $o->viaStatic();
    Child::sget();
    $n?->get();
    $m->get();
}

final class Stringy implements \Stringable
{
    public function __toString(): string
    {
        return '';
    }
}
