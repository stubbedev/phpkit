<?php

declare(strict_types=1);

final class Transliterated
{
    /** @return Closure(array<string>): string */
    public function replacing(Transliterator $transliterator): Closure
    {
        return static fn (array $matched): string => $transliterator->transliterate($matched[0]);
    }
}
