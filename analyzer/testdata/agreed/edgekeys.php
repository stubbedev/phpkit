<?php

namespace Agreed\EdgeKeys;

final class Stack
{
    /**
     * @param non-empty-list<array{string, int, int}> $frames
     * @return non-empty-list<array{string, int, int}>
     */
    public function last(array $frames): array
    {
        $index = array_key_last($frames);
        $frames[$index][1] = 5;
        $frames[$index][2] = 7;
        return $frames;
    }

    public function read(string $format): string
    {
        $result = '';
        $frames = [[$format, 0]];
        while ($frames !== []) {
            $index = array_key_last($frames);
            [$frame, $offset] = $frames[$index];
            if ($offset >= strlen($frame)) {
                array_pop($frames);
                continue;
            }
            $frames[$index][1] = $offset + 1;
            $result .= $frame[$offset];
        }
        return $result;
    }

    /**
     * @param non-empty-list<array{string, int, int}> $frames
     * @return non-empty-list<array{string, int, int}>
     */
    public function removed(array $frames): array
    {
        $index = array_key_last($frames);
        unset($frames[$index]);
        $frames[$index][1] = 5;
        return $frames;
    }

    /**
     * @param list<array{string, int, int}> $frames
     * @return list<array{string, int, int}>
     */
    public function maybeEmpty(array $frames): array
    {
        $index = array_key_first($frames);
        $frames[$index][1] = 5;
        return $frames;
    }
}
