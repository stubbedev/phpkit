<?php

namespace App\Closures;

use function App\sink;

function closures(): void
{
    $arrow = fn(string $q): string => $q . 'of the arrow';
    sink($arrow('to the arrow'));
    $taken = 'captured';
    $closure = function () use ($taken): string {
        return $taken;
    };
    $taken = 'too late';
    sink($closure());
    $shared = 'shared before';
    $change = function () use (&$shared): void {
        $shared = 'shared after';
    };
    $change();
    sink($shared);
    $outer = 'around the arrow';
    sink((fn() => fn() => $outer)()());
    sink(array_map(fn(string $i) => $i . 'mapped', ['m1', 'm2']));
    $kept = id(...);
    sink($kept('to the first class one'));
}

function id(string $s): string
{
    return $s;
}

final class Queue
{
    /** @var list<\Closure> */
    private array $jobs = [];

    public function push(\Closure $job): void
    {
        $this->jobs[] = $job;
    }

    public function run(string $with): array
    {
        return array_map(fn(\Closure $job) => $job($with), $this->jobs);
    }
}

function queued(): void
{
    $queue = new Queue();
    $local = 'local of the job';
    $queue->push(fn(string $with): string => $with . $local);
    sink($queue->run('given to the job'));
}

function counted(): string
{
    static $so = 'static start';
    $so = $so . 'static next';

    return $so;
}

function statics(): void
{
    counted();
    sink(counted());
}

/** @return \Generator<string, string, string, string> */
function yields(): \Generator
{
    $sent = yield 'first key' => 'yielded';
    sink($sent);
    yield from ['inner key' => 'inner'];

    return 'returned';
}

function generated(): void
{
    $all = yields();
    sink($all->key());
    sink($all->current());
    sink($all->send('sent'));
    $all->next();
    sink($all->getReturn());
    foreach (yields() as $key => $each) {
        sink($key);
        sink($each);
    }
    sink(iterator_to_array(yields()));
}

/** @return \Generator<int, string> */
function outer(): \Generator
{
    $back = yield from yields();
    yield $back;
}

function delegated(): void
{
    foreach (outer() as $each) {
        sink($each);
    }
}
