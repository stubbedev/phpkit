<?php

namespace Failedarguments;

/**
 * @template T
 * @param T $value
 * @param (callable(T): mixed)|null $cb
 * @return T
 */
function tap($value, $cb = null)
{
    return $value;
}

interface Disk
{
    public function get(): string;
}

/**
 * @template T
 */
class Box
{
    /**
     * @template R
     * @param callable(T): R $f
     * @return Box<R>
     */
    public function map(callable $f)
    {
        throw new \Exception();
    }

    /** @return T */
    public function first()
    {
        throw new \Exception();
    }
}

/** @param Box<mixed> $b */
function f(Disk $d, Box $b, mixed $m, $n): void
{
    tap($d->nope(), function ($r): void { $r->x(); });
    tap($d->nope, function ($r): void { $r->x(); });
    tap(nofn(), function ($r): void { $r->x(); });
    tap(Disk::zz, function ($r): void { $r->x(); });
    tap(Nope::zz(), function ($r): void { $r->x(); });
    tap($m::class, function ($r): void { $r->x(); });
    tap($n::class, function ($r): void { $r->x(); });
    tap($m->foo(), function ($r): void { $r->x(); });
    tap($n->foo(), function ($r): void { $r->x(); });
    tap($m->foo, function ($r): void { $r->x(); });
    tap($m['x'], function ($r): void { $r->x(); });
    tap($m . 'a', function ($r): void { $r->x(); });
    tap([] . 'a', function ($r): void { $r->x(); });
    tap([] + 1, function ($r): void { $r->x(); });
    tap([1]['a'], function ($r): void { $r->x(); });
    tap($undef, function ($r): void { $r->x(); });
    $z = $b->map(fn ($q) => $q::class)->first();
    echo "a $z";
    tap($d->get()->foo(), function ($r): void { $r->x(); });
    tap(new Nope(), function ($r): void { $r->x(); });
    tap($m + 1, function ($r): void { $r->x(); });
    tap(-$d, function ($r): void { $r->x(); });
    tap($d(), function ($r): void { $r->x(); });
    tap((string) $d, function ($r): void { $r->x(); });
    tap($m::X, function ($r): void { $r->x(); });
    tap($m::$y, function ($r): void { $r->x(); });
    tap($d->get()['a'], function ($r): void { $r->x(); });
}
