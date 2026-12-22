<?php

declare(strict_types=1);

namespace Checks\FileNames;

/** @param non-empty-string $name */
function named(string $name): void
{
}

/**
 * @phpstan-assert-if-true int $value
 * @phpstan-assert-if-false string $value
 */
function isNumber(mixed $value): int|bool
{
    return is_int($value) ? 1 : false;
}

final class Files
{
    public mixed $file = null;

    public function removed(mixed $mixed, string $text, ?string $nullable): void
    {
        if (unlink($mixed)) {
            named($mixed);
        }
        if (unlink($this->file)) {
            named($this->file);
        }
        if (unlink($text)) {
            named($text);
        } else {
            named($text);
        }
        if (unlink($nullable) !== false) {
            named($nullable);
        }
    }

    public function read(string $text, ?string $nullable, string $assigned, string $failed): void
    {
        if (file_get_contents($text) !== false) {
            named($text);
        }
        if (false != file_get_contents($nullable)) {
            named($nullable);
        }
        $contents = file_get_contents($assigned);
        if ($contents === false) {
            named($assigned);

            return;
        }
        named($assigned);
        if (file_get_contents($failed) !== '') {
            named($failed);
        }
    }

    public function asserted(mixed $first, mixed $second): void
    {
        if (isNumber($first) === false) {
            $first->onString();
        } else {
            $first->onInt();
        }
        $number = isNumber($second);
        if ($number === true) {
            $second->onInt();
        }
    }

    public function matched(string $text): string
    {
        $found = preg_match('/^(a)/', $text, $matches);
        if ($found === false) {
            return '';
        }

        return $matches[1] ?? '';
    }
}
