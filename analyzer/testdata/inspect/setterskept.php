<?php

namespace SettersKept;

final class Handler
{
    public ?Handler $next = null;

    public function setNext(?Handler $next): void
    {
        $this->next = $next;
    }
}

final class Context
{
    public ?Handler $handler = null;

    public ?Handler $fallback = null;

    public Handler $chained;

    private int $runs = 0;

    public function __construct()
    {
        $this->chained = new Handler();
    }

    public function setHandler(?Handler $handler): void
    {
        $this->handler = $handler;
    }

    public function setFallback(?Handler $fallback): static
    {
        $this->fallback = $fallback;

        return $this;
    }

    public function run(): void
    {
        $this->runs++;
    }

    public function release(): bool
    {
        $this->handler = null;

        return true;
    }

    public function advance(): int
    {
        $this->chained->setNext(null);

        return $this->runs;
    }

    public function clear(string $name): bool
    {
        $this->$name = null;

        return true;
    }

    public function own(): void
    {
        $this->setHandler(new Handler());
        $this->run();
        $this->handler;
        self::setFallback(new Handler());
        self::run();
        $this->release();
        $this->handler;
    }
}

function kept(Context $ctx): void
{
    $ctx->setHandler(new Handler());
    $ctx->setFallback(new Handler());
    $ctx->run();
    $ctx->handler;
}

function written(Context $ctx): void
{
    $ctx->setHandler(new Handler());
    $ctx->setFallback(null);
    $ctx->release();
    $ctx->handler;
    $ctx->clear('fallback');
    $ctx->fallback;
}

function nested(Context $ctx): void
{
    $ctx->chained->setNext(new Handler());
    $ctx->run();
    $ctx->chained->next;
    $ctx->advance();
    $ctx->chained->next;
}

function undeclared(Context $ctx): void
{
    $ctx->setHandler(new Handler());
    $ctx->missing();
    $ctx->handler;
}
