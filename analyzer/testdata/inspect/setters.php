<?php

namespace Setters;

interface Strategy
{
    public function ready(): bool;
}

final class Fast implements Strategy
{
    public function ready(): bool
    {
        return true;
    }
}

final class Slow implements Strategy
{
    public function ready(): bool
    {
        return false;
    }
}

class Base
{
    private ?Strategy $hidden = null;

    public function setHidden(?Strategy $hidden): void
    {
        $this->hidden = $hidden;
    }
}

final class Context extends Base
{
    public ?Strategy $strategy = null;

    public ?Strategy $fallback = null;

    public float $ratio = 0.0;

    public ?Strategy $hidden = null;

    public function setStrategy(?Strategy $strategy = null): void
    {
        $this->strategy = $strategy;
    }

    public function setBoth(Strategy $strategy, Strategy $fallback): static
    {
        $this->setStrategy($strategy);
        $this->setFallback($fallback);

        return $this;
    }

    public function setFallback(Strategy $given): static
    {
        $this->fallback = $given;

        return $this;
    }

    public function replaceStrategy(Strategy $strategy): bool
    {
        if (!$strategy->ready()) {
            throw new \LogicException();
        }
        self::setStrategy($strategy);

        return true;
    }

    public function setAndReset(Strategy $strategy): void
    {
        $this->strategy = $strategy;
        $this->reset();
    }

    public function setAndResetLater(Strategy $strategy): void
    {
        $this->setStrategy($strategy);
        $this->deferred();
    }

    public function setRatio(float $ratio): void
    {
        $this->ratio = $ratio;
    }

    public function setLoosely(mixed $strategy): void
    {
        if ($strategy instanceof Strategy) {
            $this->strategy = $strategy;
        }
    }

    public function own(): void
    {
        $this->setStrategy(new Fast());
        $this->strategy;
        self::setFallback(new Slow());
        $this->fallback;
    }

    public function count(): int
    {
        return 1;
    }

    private function reset(): void
    {
        $this->strategy = null;
    }

    private function deferred(): void
    {
        array_map(function (): void {
            $this->reset();
        }, [1]);
    }
}

function direct(Context $ctx): void
{
    $ctx->setStrategy(new Fast());
    $ctx->strategy;
    $ctx->count();
    $ctx->strategy;
    $ctx->setRatio(0.5);
    $ctx->strategy;
}

function delegated(Context $ctx): void
{
    $ctx->setBoth(fallback: new Slow(), strategy: new Fast());
    $ctx->strategy;
    $ctx->replaceStrategy(new Slow());
    $ctx->strategy;
}

function defaulted(Context $ctx): void
{
    $ctx->setStrategy();
    $ctx->strategy;
    $ctx->setRatio(1);
    $ctx->ratio;
}

function unsettled(Context $ctx): void
{
    $ctx->setAndReset(new Fast());
    $ctx->strategy;
    $ctx->setAndResetLater(new Fast());
    $ctx->strategy;
    $ctx->setLoosely(new Fast());
    $ctx->strategy;
    $ctx->setHidden(new Fast());
    $ctx->hidden;
}

function overwritten(Context $ctx, Context $other): void
{
    $ctx->setStrategy(new Fast());
    $ctx->strategy = new Slow();
    $ctx->replaceStrategy(new Fast());
    $ctx->strategy;
    $ctx = $other;
    $ctx->strategy;
}

function joined(Context $ctx, bool $fast): void
{
    if ($fast) {
        $ctx->setStrategy(new Fast());
    } else {
        $ctx->strategy = new Slow();
    }
    $ctx->strategy;
    if ($fast) {
        $ctx->setStrategy(new Fast());
    }
    $ctx->strategy;
}

function looped(Context $ctx, int $times): void
{
    $ctx->setStrategy(new Fast());
    while ($times-- > 0) {
        $ctx->strategy;
        $ctx->replaceStrategy(new Slow());
    }
    $ctx->strategy;
}

trait HoldsLimit
{
    public function setLimit(int $limit): void
    {
        $this->limit = $limit;
    }
}

class Limited
{
    use HoldsLimit;

    private int $limit = 0;

    private ?Strategy $strategy = null;

    public function setStrategy(?Strategy $strategy): void
    {
        $this->strategy = $strategy;
    }
}

final class Narrower extends Limited
{
}

function inherited(Limited $limited, Narrower $narrower): void
{
    $limited->setLimit(3);
    $limited->setStrategy(null);
    $narrower->setStrategy(new Fast());
    $narrower->setLimit(4);
}

function either(Context|Limited $either, ?Context $ctx): void
{
    $either->setStrategy(new Fast());
    $ctx?->setStrategy(new Fast());
    $either;
}
