<?php

use Illuminate\Bus\Batchable;
use Illuminate\Bus\BatchRepository;
use Illuminate\Container\Container;
use Illuminate\Encryption\Encrypter;

use function Illuminate\Support\enum_value;

$container = new Container();
$container->bind(BatchRepository::class, static fn () => null);
$previous = Container::setInstance($container);
$job = new class() {
    use Batchable;
};
$batch = $job->withBatchId('1')->batch();
Container::setInstance();

$tag = 'unset';
$text = openssl_encrypt('a', 'aes-128-cbc', str_repeat('k', 16), 0, str_repeat('i', 16), $tag);

return $batch === null
    && enum_value(null, 'default') === 'default'
    && enum_value('value', 'default') === 'value'
    && is_string($text) && $tag === null
    && (new Encrypter(str_repeat('k', 16)))->decrypt((new Encrypter(str_repeat('k', 16)))->encrypt('a')) === 'a';
