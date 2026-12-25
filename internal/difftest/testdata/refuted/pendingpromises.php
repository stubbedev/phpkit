<?php

use GuzzleHttp\Promise\Create;
use GuzzleHttp\Promise\EachPromise;
use GuzzleHttp\Promise\Promise;
use GuzzleHttp\Promise\PromiseInterface;

final class PendingPromises
{
    /** @var list<mixed> */
    public array $seen = [];

    private ?EachPromise $each = null;

    public function walk(?int $concurrency): bool
    {
        $this->each = new EachPromise($this->values(), ['concurrency' => $concurrency]);
        $this->each->promise()->wait();

        return $this->pending() === null;
    }

    private function values(): \Generator
    {
        $waited = new Promise(static function () use (&$waited): void {
            $waited->resolve('waited');
        });
        foreach ([1, null, Create::rejectionFor('refused'), $waited, $this->thenable(), Create::promiseFor(2)] as $value) {
            yield $value;
            array_push($this->seen, ...$this->pending());
        }
    }

    private function thenable(): object
    {
        return new class {
            public function then(callable $fulfilled): string
            {
                $fulfilled('then');

                return 'no promise';
            }
        };
    }

    private function pending(): ?array
    {
        return \Closure::bind(fn(): ?array => $this->pending, $this->each, EachPromise::class)();
    }
}

$promises = new PendingPromises();
$ended = $promises->walk(null) && $promises->walk(1) && $promises->walk(3);

try {
    current(null);
} catch (\TypeError) {
    return $ended && $promises->seen !== [] && array_all($promises->seen, static fn(mixed $item): bool => $item instanceof PromiseInterface);
}

return false;
