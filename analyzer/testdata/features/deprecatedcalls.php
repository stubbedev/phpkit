<?php

final class Exporter
{
    public static mixed $exported = null;

    /** @param resource $stream */
    public function export($stream, bool $escaped): void
    {
        fputcsv($stream, ['a']);
        fputcsv($stream, ['a'], ';', '"');
        fputcsv($stream, ['a'], ';', '"', '');
        fputcsv($stream, ['a'], escape: '');
        fputcsv($stream, ['a'], eol: "\n");
        fputcsv(...[$stream, ['a']]);
        fgetcsv($stream);
        fgetcsv($stream, escape: '');
        str_getcsv('a,b');
        str_getcsv('a,b', escape: $escaped ? '\\' : '');
        $file = new SplFileObject('php://memory');
        $file->setCsvControl(';');
        $file->setCsvControl(';', '"', '');
    }

    public function closed(): void
    {
        readdir();
        readdir(null);
        rewinddir();
        closedir();
    }

    /** @param resource|null $directory */
    public function listed($directory): void
    {
        readdir($directory);
        closedir($directory);
    }

    public function walked(self $exporter, self|array $either): void
    {
        key($exporter);
        reset($exporter);
        key($either);
        key([1]);
        array_walk($exporter, static fn() => null);
        http_build_query($exporter);
        new ArrayObject($exporter);
        new ArrayObject([]);
        new ArrayObject();
        new RecursiveArrayIterator($exporter);
        (new ArrayObject([]))->exchangeArray($exporter);
    }

    public function encoded(string $text, string $encoding, int $width): void
    {
        mb_convert_encoding($text, 'HTML-ENTITIES', 'UTF-8');
        mb_convert_encoding($text, 'BASE64');
        mb_convert_encoding($text, 'UTF-8', 'HTML-ENTITIES');
        mb_convert_encoding($text, $encoding);
        mb_check_encoding();
        mb_check_encoding(null, 'UTF-8');
        mb_check_encoding($text);
        mb_strimwidth($text, 0, -1);
        mb_strimwidth($text, 0, $width);
        mb_strimwidth($text, -2, 1);
        ord('');
        ord($text);
    }

    public function failed(string $message, int $level): void
    {
        trigger_error($message, E_USER_ERROR);
        trigger_error($message, E_USER_WARNING);
        trigger_error($message, $level);
        trigger_error($message);
        trigger_error(...);
    }

    public function reflected(object $object, mixed $value): void
    {
        new ReflectionMethod('Exporter::closed');
        new ReflectionMethod('Exporter', 'closed');
        $property = new ReflectionProperty('Exporter', 'exported');
        $property->setValue($value);
        $property->setValue('Exporter', $value);
        $property->setValue($object, $value);
        $property->setValue(null, $value);
        $property->setValue($value, $value);
    }

    public function repeated(DateTime $from, DateInterval $every): void
    {
        new DatePeriod('R4/2012-07-01T00:00:00Z/P7D');
        new DatePeriod($from, $every, 2);
    }

    public function hashed(string $text): void
    {
        hash('xxh3', $text, false, ['seed' => 'a']);
        hash('xxh3', $text, options: ['seed' => 1.5]);
        hash('xxh3', $text, false, ['seed' => 1]);
        hash('md5', $text, false, ['seed' => 'a']);
        hash('xxh3', $text);
        pow(0, -1);
        pow(2, -1);
        mt_srand(3, MT_RAND_PHP);
        mt_srand(3);
    }

    public function named(): string
    {
        return get_class();
    }

    public function handled(SessionHandlerInterface $handler, Closure $each): void
    {
        session_set_save_handler($handler, true);
        session_set_save_handler($each, $each, $each, $each, $each, $each);
        stream_context_set_option(stream_context_create(), ['http' => []]);
        stream_context_set_option(stream_context_create(), 'http', 'method', 'GET');
    }
}

final class Masks
{
    public function lossy(int $x): array
    {
        $y = $x;
        $y |= 2.5;
        return [5.5 % 2, $x << 1.5, ~5.5, '12.5' % 5, 1e30 | 1, $y];
    }

    public function exact(int $x, float $f, bool $half): array
    {
        return [5.0 % 2, $x % 2, '1.5' | '1', ~'1.5', '1e3' % 7, $x & ($half ? 1 : 1.5), $f, 5.5 * 2];
    }
}

function trigger(string $message): void
{
    if (PHP_VERSION_ID < 80400) {
        trigger_error($message, E_USER_ERROR);
    }
}
