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
