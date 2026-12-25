<?php

namespace App\TestedValues;

final class Tested
{
    const NAME = 'strlen';

    public function constant(): bool { return is_callable(self::NAME) && is_string(self::NAME); }

    public function literal(): bool { return is_callable('strlen'); }

    public function text(): bool { return is_string('a'); }

    public function chosen(bool $b): bool { return is_string($b ? 'a' : 'b'); }
}
