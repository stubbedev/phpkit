<?php

declare(strict_types=1);

namespace App;

class Order
{
    private int $calls = 0;

    /** @var list<string> */
    private array $log = [];

    public ?Order $next = null;

    /**
     * @return list<mixed>
     */
    public function all(): array
    {
        $out = [];
        foreach ([true, false] as $yes) {
            $out[] = [
                $this->ends($yes), $this->endsOnly($yes), $this->endsOnlyElse($yes), $this->returns($yes), $this->starts($yes), $this->startsAfter($yes), $this->every($yes), $this->several($yes, 2), $this->noted($yes), $this->missing($yes), $this->texts($yes),
            ];
        }

        return [
            ...$out, $this->returned(2), $this->loud(), $this->documented(), $this->explained(1), $this->kept(1), $this->finally(), $this->bound(1),
            $this->held('abc'), $this->changed('abc'), $this->counted([1, 2]), $this->made(), $this->other('abc'), $this->guarded(null), $this->calls, $this->log,
        ];
    }

    private function call(): int { return ++$this->calls; }

    private function size(): int { return count($this->log); }

    private function log(string $text): void { $this->log[] = $text; }

    private function ends(bool $yes): int
    {
        if ($yes) {
            $n = $this->call();
            $this->log('end');
        } else {
            $n = 1;
            $this->log('end');
        }

        return $n;
    }

    private function endsOnly(bool $yes): int
    {
        $n = 0;
        if ($yes) {
            $this->log('end');
        } else {
            $n = $this->call();
            $this->log('end');
        }

        return $n;
    }

    private function endsOnlyElse(bool $yes): int
    {
        $n = 0;
        if ($yes) {
            $n = $this->call();
            $this->log('end');
        } else {
            $this->log('end');
        }

        return $n;
    }

    private function returns(bool $yes): int
    {
        if ($yes) {
            $this->log('yes');

            return $this->size();
        } else {
            $this->log('no');

            return $this->size();
        }
    }

    private function starts(bool $yes): int
    {
        if ($yes) {
            $this->log('start');
            $n = 1;
        } else {
            $this->log('start');
            $n = 2;
        }

        return $n;
    }

    private function startsAfter(bool $yes): int
    {
        if ($yes && $this->size() > 3) {
            $this->log('start');
            $n = 1;
        } else {
            $this->log('start');
            $n = 2;
        }

        return $n;
    }

    private function every(bool $yes): int
    {
        if ($yes) {
            $n = $this->call();
        } else {
            $n = $this->call();
        }

        return $n + 1;
    }

    private function several(bool $yes, int $n): int
    {
        if ($yes) {
            $n += 1;
            $this->log('last');
        } elseif ($n > 1) {
            $n += 2;
            $this->log('last');
        } else {
            $n += 3;
            $this->log('last');
        }

        return $n;
    }

    private function noted(bool $yes): int
    {
        if ($yes) {
            $n = 1;
            // because
            $this->log('noted');
        } else {
            $n = 2;
            $this->log('noted');
        }

        return $n;
    }

    private function missing(bool $yes): int
    {
        $n = 2;
        if ($yes) {
            $n = 1;
            $this->log('missing');
        } elseif ($n > 2) {
            $n = 3;
            $this->log('missing');
        }

        return $n;
    }

    private function texts(bool $yes): string
    {
        if ($yes) {
            $this->log('texts');
            $text = 'a
                b';
        } else {
            $text = 'a
                b';
        }

        return $text;
    }

    private function returned(int $n): int
    {
        $n = $n * 2;
        $result = $this->call() + $n;

        return $result;
    }

    private function loud(): int
    {
        /** @var int $result */
        $result = $this->call();

        return $result;
    }

    /** @return list<string> */
    private function documented(): array
    {
        $result = [
            'a',
            'b',
        ];

        return $result;
    }

    private function explained(int $n): int
    {
        $result = $n + 1;

        // one more
        return $result;
    }

    private function kept(int $n): int
    {
        static $result = 0;
        $result = $result + $n;

        return $result;
    }

    private function finally(): int
    {
        $result = 0;
        try {
            $result = $this->call();

            return $result;
        } finally {
            $this->log("$result");
        }
    }

    private function bound(int $n): int
    {
        $also = &$result;
        $result = $n;

        return $result;
    }

    private function held(string $text): string
    {
        $length = strlen($text);
        $half = intdiv(strlen($text), 2);

        return $half . strlen($text) . $length;
    }

    private function changed(string $text): string
    {
        $length = strlen($text);
        $text .= 'd';
        $size = $this->size();
        $this->log('more');

        return $length . strlen($text) . $size . $this->size();
    }

    /** @param list<int> $list */
    private function counted(array $list): int
    {
        $count = count($list);
        if (count($list) > 1) {
            $list[] = 1;
        }

        return $count + count($list);
    }

    private function copy(): Order { return new Order(); }

    private function made(): bool
    {
        $one = $this->copy();

        return $one === $this->copy();
    }

    private function other(string $text): int
    {
        $length = strlen($text);
        $length++;

        return $length + strlen($text);
    }

    private function guarded(?string $text): int
    {
        if ($text === null) {
            $this->log('none');

            return 0;
        }
        $length = strlen($text);

        return strlen($text) + $length;
    }
}
