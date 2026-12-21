<?php

namespace SettersChained;

final class Handler
{
}

final class Context
{
    public ?Handler $handler = null;

    public ?Handler $fallback = null;

    public int $limit = 0;

    public function setHandler(?Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }

    public function setFallback(?Handler $fallback): self
    {
        $this->fallback = $fallback;

        return $this;
    }

    /** @return $this */
    public function setLimit(int $limit)
    {
        $this->limit = $limit;

        return $this;
    }

    public function withLimit(int $limit): static
    {
        $copy = clone $this;
        $copy->limit = $limit;

        return $copy;
    }

    public function delegated(?Handler $handler): static
    {
        return $this->setHandler($handler);
    }

    public function reset(): void
    {
        $this->handler = null;
    }

    public function own(): void
    {
        $this->setHandler(new Handler())->setLimit(1);
        self::setFallback(null)->setLimit(2);
        $this->handler;
    }
}

function chained(Context $ctx): void
{
    $ctx->setHandler(new Handler())->setFallback(null)->setLimit(3);
    $ctx->handler;
}

function inArgument(Context $ctx, Context $other): void
{
    $ctx->setHandler(new Handler())->setLimit($other->setLimit(4)->limit);
    $ctx->handler;
}

function reset(Context $ctx): void
{
    $ctx->setHandler(new Handler())->setLimit(5)->reset();
    $ctx->handler;
}

function copied(Context $ctx): void
{
    $ctx->withLimit(6)->setHandler(new Handler());
    $ctx->handler;
}

function delegated(Context $ctx): void
{
    $ctx->setLimit(7)->delegated(new Handler())->setFallback(null);
    $ctx->fallback;
}

function delegatedThenReset(Context $ctx): void
{
    $ctx->delegated(new Handler())->reset();
    $ctx->handler;
}

function nullsafe(?Context $ctx): void
{
    $ctx?->setHandler(new Handler())->setLimit(8);
    $ctx;
}

final class ResetThroughChain
{
    public ?Handler $handler = null;

    public function setHandler(?Handler $handler): static
    {
        $this->handler = $handler;

        return $this;
    }

    public function itself(): static
    {
        return $this;
    }

    public function reset(): static
    {
        $this->handler = null;

        return $this;
    }

    public function returnedChain(): static
    {
        return $this->itself()->reset();
    }

    public function statementChain(): void
    {
        $this->itself()->reset();
    }
}

function resetThroughChain(ResetThroughChain $ctx): void
{
    $ctx->setHandler(new Handler());
    $ctx->returnedChain();
    $ctx->handler;
    $ctx->setHandler(new Handler());
    $ctx->statementChain();
    $ctx->handler;
}

final class WrittenInChain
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

    public function both(?Handler $handler, Handler $fallback): static
    {
        return $this->setHandler($handler)->setFallback($fallback);
    }

    public function overwritten(?Handler $handler): static
    {
        return $this->setHandler($handler)->setHandler(null);
    }
}

function writtenInChain(WrittenInChain $ctx): void
{
    $ctx->both(new Handler(), new Handler());
    $ctx->handler;
    $ctx->overwritten(new Handler());
    $ctx->handler;
}

class ChainBase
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

    public function cleared(): static
    {
        return $this->setHandler(null)->setFallback(null);
    }
}

trait ChainLimits
{
    public int $limit = 0;

    public function setLimit(int $limit): static
    {
        $this->limit = $limit;

        return $this;
    }
}

final class ChainChild extends ChainBase
{
    use ChainLimits;

    public function inherited(): static
    {
        return $this->setFallback(null)->setLimit(1);
    }
}

function chainedInherited(ChainChild $ctx): void
{
    $ctx->inherited()->setHandler(new Handler());
    $ctx->handler;
    $ctx->cleared()->setHandler(new Handler());
    $ctx->handler;
}

function chainedOpen(ChainBase $ctx): void
{
    $ctx->cleared()->setHandler(new Handler());
    $ctx->handler;
}

final class ChainPassing extends ChainBase
{
    use ChainLimits;

    public function both(Handler $handler, int $limit): static
    {
        return $this->setHandler($handler)->setLimit($limit);
    }

    public function overwritten(Handler $handler): static
    {
        return $this->setHandler($handler)->cleared();
    }
}

function passedThroughInherited(ChainPassing $ctx): void
{
    $ctx->both(new Handler(), 5);
    $ctx->handler;
    $ctx->overwritten(new Handler());
    $ctx->handler;
}
