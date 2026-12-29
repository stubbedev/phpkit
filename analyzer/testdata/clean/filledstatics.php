<?php

namespace FilledStatics;

interface Output
{
    public function write(string $text): void;
}

final class Buffered implements Output
{
    private string $text = '';

    public function write(string $text): void
    {
        $this->text .= $text;
    }

    public function content(): string
    {
        return $this->text;
    }
}

class Prompt
{
    protected static ?Output $output = null;

    protected static function output(): Output
    {
        return self::$output ??= new Buffered();
    }

    public static function content(): string
    {
        if (!static::output() instanceof Buffered) {
            throw new \RuntimeException('not buffered');
        }

        return static::output()->content();
    }
}
