<?php

namespace Uses\Returned;

final class Text
{
    public function __toString(): string
    {
        return 'text';
    }

    public function own(): self
    {
        return $this;
    }
}

function made(): string
{
    return new Text();
}

function maybe(?Text $text): ?string
{
    return $text;
}

function kept(): Text|string
{
    return new Text();
}

function hidden(Text $text): \Closure
{
    return fn(): string => $text;
}
