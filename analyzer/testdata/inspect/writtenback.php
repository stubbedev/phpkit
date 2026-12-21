<?php

namespace WrittenBack;

final class Handler
{
}

final class Context
{
    public ?Handler $handler = null;

    public function byNameInClosure(Handler $handler): void
    {
        $this->handler = $handler;
        $this->wipe('handler');
    }

    private function wipe(string $name): void
    {
        array_map(function () use ($name): void {
            $this->$name = null;
        }, [1]);
    }
}

function byNameInClosure(Context $ctx): void
{
    $ctx->byNameInClosure(new Handler());
    $ctx->handler;
}

final class Bus
{
    public function announce(HandedOn $subject): void
    {
        $subject->handler = null;
    }
}

final class HandedOn
{
    public ?Handler $handler = null;

    public function __construct(private Bus $bus)
    {
    }

    public function announcing(Handler $handler): static
    {
        $this->handler = $handler;
        $this->bus->announce($this);

        return $this;
    }

    public function announcingLater(Handler $handler): static
    {
        $this->handler = $handler;
        $this->changed();

        return $this;
    }

    public function fluent(Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }

    private function changed(): void
    {
        $this->bus->announce($this);
    }
}

function handedOn(HandedOn $subject): void
{
    $subject->announcing(new Handler());
    $subject->handler;
    $subject->announcingLater(new Handler());
    $subject->handler;
    $subject->fluent(new Handler());
    $subject->handler;
}
