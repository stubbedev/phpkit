<?php

namespace GotoFlow;

final class Retrying
{
    public static function attempt(int $times): int
    {
        beginning:
        $times--;

        try {
            return random_int(0, 1) === 1 ? throw new \RuntimeException('busy') : 1;
        } catch (\RuntimeException $e) {
            if ($times < 1) {
                throw $e;
            }

            goto beginning;
        }
    }

    public static function forward(bool $early): int
    {
        if ($early) {
            $result = 1;
            goto done;
        }
        $result = 2;
        done:
        return $result;
    }
}
