<?php

use GuzzleHttp\Promise\FulfilledPromise;
use GuzzleHttp\Promise\Promise;
use GuzzleHttp\Promise\PromiseInterface;
use GuzzleHttp\Promise\RejectedPromise;
use GuzzleHttp\Promise\Utils;

final class ThrowingOnWait extends Promise
{
    public function __construct(private bool $rejects = false) {}

    public function then(?callable $onFulfilled = null, ?callable $onRejected = null): PromiseInterface
    {
        return new class($this->rejects ? $onRejected : $onFulfilled) extends Promise {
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
    public function __construct(private bool $rejects = false) {}

    public function then(?callable $onFulfilled = null, ?callable $onRejected = null): PromiseInterface
    {
        $settle = $this->rejects ? $onRejected : $onFulfilled;
        Utils::queue()->add(static fn () => $settle('queued'));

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
    && Utils::inspect(new ThrowingOnWait(true)) === ['state' => PromiseInterface::REJECTED, 'reason' => 'late']
    && Utils::inspect(new QueuedOnWait()) === ['state' => PromiseInterface::FULFILLED, 'value' => 'queued']
    && Utils::inspect(new QueuedOnWait(true)) === ['state' => PromiseInterface::REJECTED, 'reason' => 'queued'];
