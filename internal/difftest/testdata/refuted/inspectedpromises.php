<?php

use GuzzleHttp\Promise\FulfilledPromise;
use GuzzleHttp\Promise\Promise;
use GuzzleHttp\Promise\PromiseInterface;
use GuzzleHttp\Promise\RejectedPromise;
use GuzzleHttp\Promise\Utils;

final class ThrowingOnWait extends Promise
{
    public function then(?callable $onFulfilled = null, ?callable $onRejected = null): PromiseInterface
    {
        return new class($onFulfilled) extends Promise {
            public function __construct(private $settle) {}

            public function wait(bool $unwrap = true)
            {
                ($this->settle)('late');

                throw new \RuntimeException('failed after it was settled');
            }
        };
    }
}

final class QueuedOnWait extends Promise
{
    public function then(?callable $onFulfilled = null, ?callable $onRejected = null): PromiseInterface
    {
        Utils::queue()->add(static fn () => $onFulfilled('queued'));

        return new class extends Promise {
            public function wait(bool $unwrap = true)
            {
                throw new \RuntimeException('failed before the queue ran');
            }
        };
    }
}

$waited = new Promise(static function () use (&$waited): void {
    $waited->resolve('waited');
});
$failure = new \RuntimeException('failed');

return Utils::inspect(new FulfilledPromise(1)) === ['state' => PromiseInterface::FULFILLED, 'value' => 1]
    && Utils::inspect($waited) === ['state' => PromiseInterface::FULFILLED, 'value' => 'waited']
    && Utils::inspect(new RejectedPromise($failure)) === ['state' => PromiseInterface::REJECTED, 'reason' => $failure]
    && Utils::inspect(new ThrowingOnWait()) === ['state' => PromiseInterface::FULFILLED, 'value' => 'late']
    && Utils::inspect(new QueuedOnWait()) === ['state' => PromiseInterface::FULFILLED, 'value' => 'queued'];
