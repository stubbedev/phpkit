<?php

final class Versions
{
    public function compared(string $text): string
    {
        if (version_compare(PHP_VERSION, '8.2.0', '<')) {
            return utf8_encode($text);
        }
        if (version_compare('8.2', PHP_VERSION, 'gt')) {
            return utf8_encode($text);
        }
        if (version_compare(phpversion(), '8.2.0', 'lt') === true) {
            return utf8_encode($text);
        }
        if (version_compare(PHP_VERSION, '8.2.0') < 0) {
            return utf8_encode($text);
        }
        if (version_compare(\PHP_VERSION, '8.2') === -1) {
            return utf8_encode($text);
        }
        if (version_compare(PHP_VERSION, '8.2.7', '<')) {
            return utf8_encode($text);
        }
        if (version_compare(PHP_VERSION, $text, '<')) {
            return utf8_encode($text);
        }
        return $text;
    }

    public function numbered(string $text): string
    {
        if (PHP_MAJOR_VERSION < 8) {
            return utf8_encode($text);
        }
        if (PHP_MAJOR_VERSION === 8 && PHP_MINOR_VERSION < 2) {
            return utf8_encode($text);
        }
        if (PHP_MAJOR_VERSION > 8 || PHP_MAJOR_VERSION === 8 && PHP_MINOR_VERSION >= 2) {
            return $text;
        }
        return utf8_encode($text);
    }

    public function texts(string $text): string
    {
        if (PHP_VERSION < '8.2') {
            return utf8_encode($text);
        }
        if ((float) PHP_VERSION < 8.2) {
            return utf8_encode($text);
        }
        if (PHP_VERSION_ID < 80207) {
            return utf8_encode($text);
        }
        return PHP_VERSION >= '8.2' ? $text : utf8_encode($text);
    }

    public function returned(string $text): string
    {
        if (version_compare(PHP_VERSION, '8.2', '>=')) {
            return $text;
        }
        return utf8_encode($text);
    }

    public function negated(string $text, bool $wanted): string
    {
        if (!version_compare(PHP_VERSION, '8.2', '<') || !$wanted) {
            return $text;
        }
        $encode = static fn (string $part): string => utf8_encode($part);
        return $encode($text) . utf8_encode($text);
    }

    public function loops(array $texts): void
    {
        foreach ($texts as $text) {
            if (PHP_VERSION_ID >= 80200) {
                continue;
            }
            echo utf8_encode((string) $text);
        }
        while (PHP_MINOR_VERSION < 2) {
            echo utf8_encode('a');
        }
        echo utf8_encode('b');
    }

    public function chosen(string $text): string
    {
        switch (PHP_MAJOR_VERSION) {
            case 7:
                return utf8_encode($text);
            case 8:
                echo utf8_encode($text);
        }
        switch (true) {
            case PHP_VERSION_ID < 80200:
                return utf8_encode($text);
            default:
                echo $text;
        }
        return $text;
    }

    public function newer(array $numbers, string $text): void
    {
        if (version_compare(PHP_VERSION, '8.4', '>=')) {
            array_find($numbers, static fn (mixed $n): bool => $n === 1);
            array_fnd($numbers, static fn (mixed $n): bool => $n === 1);
            echo PHP_ROUND_CEILING;
            new Dom\TokenList();
            mb_trim(null);
        }
        if (PHP_VERSION_ID >= 80300) {
            array_find($numbers, static fn (mixed $n): bool => $n === 1);
        }
        if (PHP_VERSION_ID < 80300) {
            array_find($numbers, static fn (mixed $n): bool => $n === 1);
        }
        if (PHP_MAJOR_VERSION < 8) {
            get_magic_quotes_gpc();
            create_function('', '');
            mysql_connect();
            hash('md5', $text, false, []);
            trim(null);
            strlen();
            imagepolygon($text, [], 3, 1);
        }
    }

    public function syntax(string $text): void
    {
        if (PHP_VERSION_ID < 80100) {
            echo (integer) $text, 5.5 % 2, $this->old();
        }
        if (PHP_VERSION_ID >= 80100) {
            echo (integer) $text, 5.5 % 2, $this->old();
        }
    }

    /** @deprecated */
    private function old(): string
    {
        return 'old';
    }
}

if (PHP_VERSION_ID < 80200) {
    function encoded(string $text): string
    {
        return utf8_encode($text);
    }

    final class Encoder
    {
        public function encode(string $text): string
        {
            return utf8_encode($text);
        }
    }
}

if (version_compare(PHP_VERSION, '8.2', '>=')) {
    return;
}

echo utf8_encode('c');
