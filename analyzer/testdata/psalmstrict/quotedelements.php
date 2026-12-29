<?php

declare(strict_types=1);

namespace QuotedElements;

function known(\SimpleXMLElement $xml): string
{
    if (!isset($xml->{'discriminator-map'})) {
        return '';
    }
    $types = [];
    foreach ($xml->{'discriminator-map'}->mapping as $element) {
        $types[] = (string) $element['type'];
    }
    return implode(',', $types);
}

function misused(\SimpleXMLElement $xml): int
{
    return isset($xml->{'discriminator-map'}) ? $xml->{'discriminator-map'}->missing() : 0;
}

final class Settings
{
    public ?Settings $next = null;
}

function unknown(Settings $settings): mixed
{
    return isset($settings->{'next-one'}) ? $settings->{'next-one'}->next : null;
}

$xml = new \SimpleXMLElement('<class><discriminator-map><mapping type="a"/><mapping type="b"/></discriminator-map></class>');
echo known($xml), "\n";
try {
    echo misused($xml), "\n";
} catch (\Error $error) {
    echo $error->getMessage(), "\n";
}
