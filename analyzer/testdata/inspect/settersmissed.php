<?php

namespace SettersMissed;

final class Handler
{
}

final class Registry
{
    private ?Early $subject = null;

    public function register(Early $subject): void
    {
        $this->subject = $subject;
    }

    public function announce(): void
    {
        if ($this->subject !== null) {
            $this->subject->handler = null;
        }
    }
}

final class Early
{
    public ?Handler $handler = null;

    public function __construct(private Registry $registry)
    {
        $registry->register($this);
    }

    public function announcing(Handler $handler): static
    {
        $this->handler = $handler;
        $this->registry->announce();

        return $this;
    }

    public function quiet(Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }

    public function ping(): void
    {
        $this->registry->announce();
    }
}

function early(Early $early): void
{
    $early->announcing(new Handler());
    $early->handler;
    $early->quiet(new Handler());
    $early->handler;
    $early->ping();
    $early->handler;
}

final class Fluent
{
    public ?Handler $handler = null;

    public function __construct(private Registry $registry)
    {
    }

    public function announcing(Handler $handler): static
    {
        $this->handler = $handler;
        $this->registry->announce();

        return $this;
    }
}

function fluent(Fluent $fluent): void
{
    $fluent->announcing(new Handler());
    $fluent->handler;
}

final class Sorter
{
    public function shrink(?Handler &$items): void
    {
        $items = null;
    }

    public function count(?Handler $items): int
    {
        return $items === null ? 0 : 1;
    }

    public static function shrinkStatic(?Handler &$items): void
    {
        $items = null;
    }
}

final class Taker
{
    public function __construct(?Handler &$items)
    {
        $items = null;
    }
}

final class Lent
{
    public ?Handler $items = null;

    public function __construct(private Sorter $sorter)
    {
    }

    public function throughOwn(?Handler $items): static
    {
        $this->items = $items;
        $this->drop($this->items);

        return $this;
    }

    public function throughOther(?Handler $items, Sorter $sorter): static
    {
        $this->items = $items;
        $sorter->shrink($this->items);

        return $this;
    }

    public function throughProperty(?Handler $items): static
    {
        $this->items = $items;
        $this->sorter->shrink($this->items);

        return $this;
    }

    public function throughStatic(?Handler $items): static
    {
        $this->items = $items;
        Sorter::shrinkStatic($this->items);

        return $this;
    }

    public function throughConstructor(?Handler $items): static
    {
        $this->items = $items;
        new Taker($this->items);

        return $this;
    }

    public function throughLocal(?Handler $items): static
    {
        $this->items = $items;
        $sorter = $this->sorter;
        $sorter->shrink($this->items);

        return $this;
    }

    public function byValue(?Handler $items, Sorter $sorter): static
    {
        $this->items = $items;
        $this->sorter->count($this->items);
        $sorter->count($this->items);
        $this->counted($this->items);

        return $this;
    }

    private function drop(?Handler &$items): void
    {
        $items = null;
    }

    private function counted(?Handler $items): int
    {
        return $items === null ? 0 : 1;
    }
}

function lent(Lent $lent, Sorter $sorter): void
{
    $lent->throughOwn(new Handler());
    $lent->items;
    $lent->throughOther(new Handler(), $sorter);
    $lent->items;
    $lent->throughProperty(new Handler());
    $lent->items;
    $lent->throughStatic(new Handler());
    $lent->items;
    $lent->throughConstructor(new Handler());
    $lent->items;
    $lent->throughLocal(new Handler());
    $lent->items;
    $lent->byValue(new Handler(), $sorter);
    $lent->items;
}

class Grand
{
    public ?Handler $handler = null;

    public function reset(): void
    {
        $this->handler = null;
    }
}

class Middle extends Grand
{
}

final class Child extends Middle
{
    public function throughGrand(Handler $handler): static
    {
        $this->handler = $handler;
        Grand::reset();

        return $this;
    }

    public function throughUnrelated(Handler $handler): static
    {
        $this->handler = $handler;
        Unrelated::reset();

        return $this;
    }
}

final class Unrelated
{
    public static function reset(): void
    {
    }
}

function grand(Child $child): void
{
    $child->throughGrand(new Handler());
    $child->handler;
    $child->throughUnrelated(new Handler());
    $child->handler;
}

final class Delegating
{
    public ?Handler $handler = null;

    public ?Handler $fallback = null;

    public function setHandler(?Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }

    public function setFallback(?Handler $fallback): static
    {
        $this->fallback = $fallback;

        return $this;
    }

    public function delegated(?Handler $handler): static
    {
        return $this->setHandler($handler);
    }

    public function chainedInside(?Handler $handler): static
    {
        return $this->setHandler($handler)->setFallback(null);
    }
}

function delegating(Delegating $ctx): void
{
    $ctx->delegated(new Handler())->setFallback(new Handler());
    $ctx->fallback;
}

function chainedInside(Delegating $ctx): void
{
    $ctx->chainedInside(new Handler())->setHandler(null);
    $ctx->handler;
}

final class Shrinker
{
    public function count(?Handler &$items): int
    {
        $items = null;

        return 0;
    }
}

final class Rebound
{
    public ?Handler $items = null;

    public function rebound(?Handler $items, Sorter $sorter, Shrinker $shrinker): static
    {
        $this->items = $items;
        $sorter = $shrinker;
        $sorter->count($this->items);

        return $this;
    }

    public function kept(?Handler $items, Sorter $sorter): static
    {
        $this->items = $items;
        $sorter->count($this->items);

        return $this;
    }
}

function rebound(Rebound $rebound, Sorter $sorter, Shrinker $shrinker): void
{
    $rebound->rebound(new Handler(), $sorter, $shrinker);
    $rebound->items;
    $rebound->kept(new Handler(), $sorter);
    $rebound->items;
}

final class OpenRegistry
{
    private ?Open $subject = null;

    public function register(Open $subject): void
    {
        $this->subject = $subject;
    }

    public function announce(): void
    {
        if ($this->subject !== null) {
            $this->subject->handler = null;
        }
    }
}

class Open
{
    public ?Handler $handler = null;

    public function __construct(protected OpenRegistry $registry)
    {
    }

    public function announcing(Handler $handler): static
    {
        $this->handler = $handler;
        $this->registry->announce();

        return $this;
    }

    public function quiet(Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }
}

final class Registered extends Open
{
    public function __construct(OpenRegistry $registry)
    {
        parent::__construct($registry);
        $registry->register($this);
    }
}

function open(Open $open): void
{
    $open->announcing(new Handler());
    $open->handler;
    $open->quiet(new Handler());
    $open->handler;
}

final class LocalReceiver
{
    public ?Handler $items = null;

    public function __construct(private Sorter $sorter)
    {
    }

    public function fromProperty(?Handler $items): static
    {
        $this->items = $items;
        $sorter = $this->sorter;
        $sorter->count($this->items);

        return $this;
    }

    public function created(?Handler $items): static
    {
        $this->items = $items;
        $sorter = new Sorter();
        $sorter->count($this->items);

        return $this;
    }

    public function shrunk(?Handler $items): static
    {
        $this->items = $items;
        $sorter = new Sorter();
        $sorter->shrink($this->items);

        return $this;
    }

    public function reassigned(?Handler $items, Shrinker $shrinker, bool $swap): static
    {
        $this->items = $items;
        $sorter = new Sorter();
        if ($swap) {
            $sorter = $shrinker;
        }
        $sorter->count($this->items);

        return $this;
    }
}

function localReceiver(LocalReceiver $local, Shrinker $shrinker): void
{
    $local->fromProperty(new Handler());
    $local->items;
    $local->created(new Handler());
    $local->items;
    $local->shrunk(new Handler());
    $local->items;
    $local->reassigned(new Handler(), $shrinker, true);
    $local->items;
}
