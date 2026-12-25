<?php

declare(strict_types=1);

final class DeclaredClosures
{
    public function buffered(bool $empty): Closure
    {
        return static function () use ($empty): string {
            if ($empty) {
                return '';
            }

            return ob_get_clean();
        };
    }

    public function found(string $text): Closure
    {
        return static fn (string $part): int => strpos($text, $part);
    }

    public function listed(): Closure
    {
        return /** @return list<int> */ static function (string $part): array {
            return [$part];
        };
    }

    public function counted(string $text): Closure
    {
        return static function (string $part) use ($text): int {
            $position = strpos($text, $part);

            return $position === false ? 0 : $position;
        };
    }

    public function __toString(): string
    {
        $length = static fn (string $part): int => strlen($part);

        return (string) $length('a');
    }
}
