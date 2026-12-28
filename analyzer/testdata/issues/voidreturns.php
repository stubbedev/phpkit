<?php

namespace VoidReturns;

class Logs
{
    /**
     * @param string $text
     *
     * @return string
     */
    public function write($text): void
    {
        if ($text !== '') {
            echo $text;
        }
    }

    /** @return int */
    public function leave(int $n): void
    {
        if ($n > 1) {
            return;
        }
        echo $n;
    }

    /** @return string */
    public function told(int $n)
    {
        if ($n > 1) {
            return 'many';
        }
    }

    public function typed(int $n): string
    {
        if ($n > 1) {
            return 'many';
        }
    }
}
