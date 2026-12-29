<?php

namespace TaggedNevers;

final class Items
{
    public function count(): int
    {
        return 1;
    }
}

interface Stopping
{
    /** @return never */
    public function stop();
}

class ComesBack implements Stopping
{
    public function stop()
    {
        echo "came back\n";
    }
}

function guarded(Stopping $stopping, ?Items $items): int
{
    if ($items === null) {
        $stopping->stop();
    }
    return $items->count();
}

function coalesced(Stopping $stopping, ?Items $items): int
{
    $items ?? $stopping->stop();
    return $items->count();
}

function connected(Stopping $stopping, ?Items $items): int
{
    $items !== null || $stopping->stop();
    return $items->count();
}

function chosen(Stopping $stopping, ?Items $items): int
{
    $items === null ? $stopping->stop() : $items;
    return $items->count();
}

function matched(Stopping $stopping, ?Items $items): int
{
    match ($items) {
        null => $stopping->stop(),
        default => $items,
    };
    return $items->count();
}

function after(Stopping $stopping, Items $items): void
{
    $stopping->stop();
    $items->missing();
}

function unassigned(Stopping $stopping, bool $known): int
{
    if ($known) {
        $count = 1;
    } else {
        $stopping->stop();
    }
    return $count;
}

function unanswered(Stopping $stopping): int
{
    $stopping->stop();
}

class Open
{
    /** @return never */
    public function stop()
    {
        exit(1);
    }

    /** @return never */
    final public function stopFinally()
    {
        exit(1);
    }

    /** @return never */
    public static function halt()
    {
        exit(1);
    }

    public function overridden(Items $items): void
    {
        $this->stop();
        $items->missing();
    }

    public function late(Items $items): void
    {
        static::halt();
        $items->missing();
    }
}

/** @return never */
function sometimes(bool $fails)
{
    if ($fails) {
        exit(1);
    }
}

function trusted(?Items $items): int
{
    if ($items === null) {
        sometimes(false);
    }
    return $items->count();
}

function run(\Closure $call): void
{
    try {
        $call();
    } catch (\Error $error) {
        echo $error->getMessage(), "\n";
    }
}

run(fn() => guarded(new ComesBack(), null));
run(fn() => coalesced(new ComesBack(), null));
run(fn() => connected(new ComesBack(), null));
run(fn() => chosen(new ComesBack(), null));
run(fn() => matched(new ComesBack(), null));
run(fn() => after(new ComesBack(), new Items()));
run(fn() => unassigned(new ComesBack(), false));
run(fn() => unanswered(new ComesBack()));
run(fn() => trusted(null));

// silent from here
/** @return never */
function exits()
{
    exit(1);
}

/** @return never */
function exitsEither(bool $first)
{
    if ($first) {
        exits();
    } else {
        exit(2);
    }
}

/** @return never */
function exitsTried()
{
    try {
        exits();
    } finally {
        echo 'left';
    }
}

function byFunction(?Items $items): int
{
    if ($items === null) {
        exits();
    }
    return $items->count();
}

function byEither(?Items $items): int
{
    $items ?? exitsEither(true);
    return $items->count();
}

function byTried(?Items $items): int
{
    $items !== null || exitsTried();
    return $items->count();
}

function byFinal(Open $open, ?Items $items): int
{
    if ($items === null) {
        $open->stopFinally();
    }
    return $items->count();
}

function byNamed(?Items $items): int
{
    if ($items === null) {
        Open::halt();
    }
    return $items->count();
}

function unanswerable(): int
{
    exits();
}

function byBuiltin(): int
{
    json_decode('{', false, 512, JSON_THROW_ON_ERROR);
}
