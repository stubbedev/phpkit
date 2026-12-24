<?php

$formatted = static function (?DateTimeInterface $time): ?string {
    if (null === $kept = $time) {
        return null;
    }

    return $time->format('U');
};

return $formatted(null) === null && $formatted(new DateTimeImmutable('@1')) === '1';
