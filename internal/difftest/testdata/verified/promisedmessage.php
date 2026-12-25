<?php

final class Message
{
}

/** @template TValue */
interface Pending
{
    /**
     * @template TFulfilled
     * @param callable(TValue): TFulfilled $onFulfilled
     * @return Pending<TFulfilled>
     */
    public function then(callable $onFulfilled): Pending;
}

final class Sent
{
    /** @param Pending<mixed> $pending */
    public function __construct(private readonly Pending $pending)
    {
    }

    /** @return Pending<string> */
    public function named(): Pending
    {
        return $this->pending->then(static fn(Message $message): string => $message::class);
    }
}
