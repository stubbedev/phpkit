<?php

declare(strict_types=1);

namespace PsalmStrict\Lowered;

final class Site
{
    /** @param 'lax'|'strict'|null $site */
    public function name(?string $site): string
    {
        return $site === null ? '' : strtolower($site);
    }

    /** @param lowercase-string $text */
    public function text(string $text): string
    {
        return strtolower($text);
    }

    public function twice(string $text): string
    {
        return strtolower(strtolower($text));
    }

    public function plain(string $text): string
    {
        return strtolower($text);
    }

    /** @param 'Lax'|'strict' $site */
    public function mixedCase(string $site): string
    {
        return strtolower($site);
    }

    /** @param lowercase-string $text */
    public function suffixed(string $text, string $suffix): string
    {
        return strtolower($text . $suffix);
    }
}
