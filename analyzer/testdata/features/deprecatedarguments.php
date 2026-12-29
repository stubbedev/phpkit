<?php

trait Counting
{
    public static int $count = 0;

    public static function add(): int
    {
        return Counting::add() + self::$count + Counting::$count;
    }
}

final class Counted
{
    use Counting;
    public const FIRST = 1;
}

class Opened
{
}

final class Arguments
{
    public function traits(): array
    {
        Counting::$count = 2;
        return [Counting::add(), Counting::$count, isset(Counting::$count), Counting::add(...), Counted::add(), Counted::$count];
    }

    public function encodings(string $text, bool $either): array
    {
        return [
            mb_strlen($text, 'HTML'),
            mb_substr($text, 0, encoding: 'base64'),
            mb_convert_encoding($text, 'html-entities', 'UTF-8'),
            mb_convert_encoding($text, 'Base64'),
            mb_encode_mimeheader($text, 'UUENCODE'),
            mb_check_encoding($text, $either ? 'BASE64' : 'QPrint'),

            mb_convert_encoding($text, 'UTF-8', 'HTML-ENTITIES'),
            mb_check_encoding($text, $either ? 'BASE64' : 'UTF-8'),
            mb_strlen($text, '8bit'),
        ];
    }

    public function numbers(string $text, int $below, int $any): array
    {
        $zero = 0;
        $zero **= -1;
        return [
            ord('ab'), ord(''), ord('é'), ord($below < 0 ? 'ab' : 'cd'),
            0 ** -1, 0.0 ** -2.5, '0' ** -1, 0 ** ($below < 0 ? $below : -1), pow(0, -1), pow(exponent: -0.5, num: 0.0), pow(null, -1),

            ord('a'), ord($text), ord(5), fpow(0, -1), 0 ** 2, 0 ** $any, $any ** -1, 0 ** -0.0, pow(-1, 0),
        ];
    }

    public function constants(ReflectionClass $any): array
    {
        return [
            (new ReflectionClass(Counted::class))->getConstant('SECOND'),

            (new ReflectionClass(Counted::class))->getConstant('FIRST'),
            (new ReflectionClass(Opened::class))->getConstant('SECOND'),
            $any->getConstant('SECOND'),
        ];
    }

    public function handlers(XMLParser $parser, string $any): void
    {
        xml_set_default_handler($parser, 'readDefault');
        xml_set_character_data_handler($parser, '');
        xml_set_element_handler($parser, 'strlen', 'readEnd');
        xml_set_element_handler($parser, null, false);

        xml_set_default_handler($parser, 'strlen');
        xml_set_default_handler($parser, null);
        xml_set_default_handler($parser, $any);
        xml_set_default_handler($parser, [$this, 'handlers']);
    }

    public function connections(\PgSql\Connection $connection): array
    {
        return [
            pg_last_error(), pg_version(null), pg_query('SELECT 1'), pg_escape_string('a'), pg_trace('/tmp/trace'), pg_lo_create(5), pg_lo_import('/tmp/a'),

            pg_last_error($connection), pg_query($connection, 'SELECT 1'), pg_escape_string($connection, 'a'), pg_trace('/tmp/trace', 'w', $connection), pg_lo_create($connection), pg_lo_import($connection, '/tmp/a'),
        ];
    }

    public function modes(PDO $pdo, PDOStatement $statement): array
    {
        $statement->setFetchMode(PDO::FETCH_CLASS | PDO::FETCH_SERIALIZE, Counted::class);
        return [
            $pdo->query('SELECT 1', PDO::FETCH_CLASS | PDO::FETCH_SERIALIZE, Counted::class),
            $statement->fetchAll(PDO::FETCH_CLASS | PDO::FETCH_SERIALIZE, Counted::class),
            $statement->fetch(PDO::FETCH_SERIALIZE),

            $statement->fetchAll(PDO::FETCH_CLASS, Counted::class),
        ];
    }

    public function foreign(FFI $ffi): array
    {
        return [FFI::new('int'), FFI::type('int'), $ffi->new('int'), $ffi->type('int')];
    }

    public function files(string $path, SplFileObject $given): array
    {
        $file = new SplFileObject($path);
        $file->setFlags(SplFileObject::READ_CSV);
        while (!$file->eof()) {
            $file->fgetcsv();
        }
        $file->fputcsv(['a'], ';');
        return [
            (new SplTempFileObject())->fgetcsv(';', '"'),

            $given->fgetcsv(),
            $file->fgetcsv(escape: ''),
            $file->fgetcsv(',', '"', ''),
        ];
    }

    public function controlled(string $path): array|false
    {
        $file = new SplFileObject($path);
        $file->setCsvControl(',', '"', '');
        return $file->fgetcsv();
    }

    public function handed(string $path): array|false
    {
        $file = new SplFileObject($path);
        $this->prepare($file);
        return $file->fgetcsv();
    }

    private function prepare(SplFileObject $file): void
    {
        $file->setCsvControl(',', '"', '');
    }
}

/**
 * @param int<0, 255> $byte
 * @param int<256, max> $large
 */
function characters(int $any, int $byte, int $large): string
{
    return chr(256) . chr(-1) . chr($large) . chr($any) . chr($byte) . chr(255) . chr(0);
}
