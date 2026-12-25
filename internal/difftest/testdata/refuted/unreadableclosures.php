<?php

final class UnreadableClosures
{
    public static function countsBraces(string $file, int $end): bool
    {
        $code = @file($file);
        $inClosure = false;
        $braces = 0;
        $counted = false;
        for ($i = 0; $i < $end; ++$i) {
            if (!$inClosure) {
                $inClosure = @str_contains($code[$i], 'function (');
            }

            if ($inClosure) {
                $counted = true;
                $braces += substr_count($code[$i], '{') - substr_count($code[$i], '}');
                $inClosure = $braces > 0;
            }
        }

        return $counted;
    }
}

return UnreadableClosures::countsBraces('data:,function%20()%20%7B', 1) && !UnreadableClosures::countsBraces(__DIR__ . '/missing', 3);
