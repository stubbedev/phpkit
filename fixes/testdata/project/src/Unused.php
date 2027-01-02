<?php

declare(strict_types=1);

namespace App;

final class Unused
{
    private int $seen = 0;

    public function reached(int $number): int
    {
        switch ($number) {
            case 1:
                return 2;
                break;
            case 2:
                return 3;
                // Somebody may want to know.
                $number++;
        }
        if ($number > 10) {
            throw new \LogicException('large');

            $number = 3;

            return $number;
        }

        return $number;

        function late(): void {}
    }

    public function generates(): iterable
    {
        return [];
        yield 1;
    }

    public function jumps(int $number): int
    {
        goto end;
        $number++;
        end:
        return $number;
    }

    public function assigned(int $number, string $text): string
    {
        $unread = 1;
        $counted = $this->counted($number);
        $guard = $this->guard();
        /** @var int $told */
        $told = 2;
        $first = $second = $number;
        if ($third = $this->counted($number)) {
            $text .= 'a';
        }
        $same = 'b';
        $text .= $same;
        $same = 'b';
        $again = 'c';
        $text .= $again;
        $again = 'd';
        $freed = new \stdClass();
        $text .= get_debug_type($freed);
        $freed = null;

        return $text . $same . $second;
    }

    private function guard(): object
    {
        $this->seen++;

        return new \stdClass();
    }

    private function counted(int $number): int
    {
        return $this->seen += $number;
    }

    public function expressions(int $number, ?string $text): void
    {
        $number + 1;
        $number === 1;
        $text;
        $this->seen;
        is_int($number);
        strlen('a');
        new \stdClass();
    }

    /** @param list<non-empty-string> $texts */
    public function called(array $texts): array
    {
        $none = [];

        return array_filter($texts) + array_filter($none) + array_filter([1, 2]);
    }

    public function cases(int $number, string $text): string
    {
        switch ($number) {
            case 1:
            case 2:
            case 1:
                $text .= 'a';
                break;
            case 2:
                $text .= 'b';
                break;
            case 3:
                $text .= 'c';
            case 1:
                $text .= 'd';
                break;
            case 'e':
                $text .= 'e';
                break;
            default:
                $text .= 'f';
        }

        return $text;
    }
}
