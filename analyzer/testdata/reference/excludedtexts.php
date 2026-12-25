<?php

namespace ExcludedTexts;

interface Stream
{
    public function read(int $length): string;
}

function combined(Stream $stream, bool $carriage): string
{
    $character = $stream->read(1);
    if ($carriage && $character === "\n") {
        return 'both';
    }
    if ($carriage && $character !== "\n") {
        return 'first';
    }
    if (!$carriage && $character === "\n") {
        return 'second';
    }

    return 'none';
}

function repeated(string $text): int
{
    if ($text === 'x') {
        return 1;
    }
    if ($text === 'x') {
        return 2;
    }
    if ($text === 'y') {
        return 3;
    }

    return 0;
}

function switched(string $text): int
{
    if ($text != 'x') {
        switch ($text) {
            case 'y':
                return 1;
            case 'x':
                return 2;
        }
    }

    return 0;
}

function matched(string $text): int
{
    if ($text === 'x' || $text === '1') {
        return 1;
    }

    return match ($text) {
        'y' => 2,
        'x' => 3,
        default => 0,
    };
}

function listed(string $text): int
{
    if (in_array($text, ['x', 'y'], true)) {
        return 1;
    }

    return 'y' === $text ? 2 : 0;
}

function throughAnother(string $text, string $other): bool
{
    if ($text === 'x') {
        return false;
    }

    return $other === 'x' && $other === $text;
}

function related(string $tag): string
{
    if ($tag !== '</>') {
        $style = substr($tag, 1);
    }

    return $tag === '</>' ? 'close' : $style;
}

function joined(string $text, bool $other): int
{
    if ($other) {
        if ($text === 'x') {
            return 1;
        }
    } else {
        $text = 'y';
    }

    return $text === 'x' ? 2 : 0;
}

function numbers(string $text): int
{
    if ($text != '10') {
        return $text === '1e1' ? 1 : 0;
    }

    return $text === '1e1' ? 1 : 0;
}

function numbersToo(string $text): int
{
    if ($text === '10') {
        return 1;
    }

    return $text == '10' ? 2 : 0;
}

function rewritten(string $text, string $other): int
{
    if ($text === 'x') {
        return 1;
    }
    $text = $other;

    return $text === 'x' ? 2 : 0;
}

function halfRuledOut(string $text, bool $other): int
{
    if ($other && $text === 'x') {
        return 1;
    }

    return $text === 'x' ? 2 : 0;
}

function changedInLoop(string $text): int
{
    $steps = 0;
    while ($text !== 'xxx') {
        $text .= 'x';
        if ($text === 'xxx') {
            $steps++;
        }
        if (++$steps > 9) {
            break;
        }
    }

    return $text === 'xxx' ? $steps : 0;
}

function throughReference(string $text): int
{
    if ($text === 'x') {
        return 1;
    }
    $alias = &$text;
    $alias = 'x';

    return $text === 'x' ? 2 : 0;
}

final class Held
{
    public string $text = '';

    public function kept(): int
    {
        if ($this->text === 'x') {
            return 1;
        }

        return $this->text === 'x' ? 2 : 0;
    }

    public function forgotten(callable $change): int
    {
        if ($this->text === 'x') {
            return 1;
        }
        $change($this);

        return $this->text === 'x' ? 2 : 0;
    }
}
