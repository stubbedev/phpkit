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

class Named
{
    public ?Handler $handler = null;

    public function reset(): void
    {
        $this->handler = null;
    }
}

final class Indirect extends Named
{
    /** @var list<Handler> */
    public array $handlers = [];

    public ?Handler $hooked = null {
        set {
            $this->hooked = null;
            $this->handler = null;
        }
    }

    public function throughParent(Handler $handler): static
    {
        $this->handler = $handler;
        parent::reset();

        return $this;
    }

    /** @param list<Handler> $handlers */
    public function throughReference(array $handlers): static
    {
        $this->handlers = $handlers;
        array_pop($this->handlers);

        return $this;
    }

    public function throughLoop(Handler $handler): static
    {
        $this->handler = $handler;
        foreach ([null] as $this->handler) {
        }

        return $this;
    }

    public function throughHook(Handler $handler): static
    {
        $this->handler = $handler;
        $this->hooked = null;

        return $this;
    }

    public function throughHookLater(Handler $handler): static
    {
        $this->handler = $handler;
        $this->hook();

        return $this;
    }

    private function hook(): void
    {
        $this->hooked = null;
    }
}

function indirect(Indirect $indirect): void
{
    $indirect->throughParent(new Handler());
    $indirect->handler;
    $indirect->throughReference([new Handler()]);
    $indirect->handlers;
    $indirect->throughLoop(new Handler());
    $indirect->handler;
    $indirect->throughHook(new Handler());
    $indirect->handler;
    $indirect->throughHookLater(new Handler());
    $indirect->handler;
}

abstract class Unknown
{
    public ?Handler $handler = null;

    public function throughAbstract(Handler $handler): static
    {
        $this->handler = $handler;
        $this->changed();

        return $this;
    }

    public function throughClosure(Handler $handler): static
    {
        $this->handler = $handler;
        array_map(fn () => $this->reset(), [1]);

        return $this;
    }

    public function throughItself(?Handler $handler): static
    {
        $this->handler = $handler;
        if ($handler !== null) {
            $this->throughItself(null);
        }

        return $this;
    }

    public function reset(): void
    {
        $this->handler = null;
    }

    abstract protected function changed(): void;
}

function unknown(Unknown $unknown): void
{
    $unknown->throughAbstract(new Handler());
    $unknown->handler;
    $unknown->throughClosure(new Handler());
    $unknown->handler;
    $unknown->throughItself(new Handler());
    $unknown->handler;
}
