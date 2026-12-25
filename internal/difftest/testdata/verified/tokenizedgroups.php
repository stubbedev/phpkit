<?php

function highlighted(string $json): ?string
{
    return preg_replace_callback('/("[^"]*")(\s*:)?|\b(true|false|null)\b|(-?\d+)/', static function (array $m): string {
        if ('' !== $m[1]) {
            return isset($m[2]) && '' !== $m[2] ? 'key' : 'text';
        }

        return isset($m[3]) && '' !== $m[3] ? 'word' : $m[4];
    }, $json);
}

$method = new ReflectionMethod(\Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer::class, 'formatLogContext');
$body = implode('', array_slice(file($method->getFileName()), $method->getStartLine() - 1, $method->getEndLine() - $method->getStartLine() + 1));
$patterns = array_filter(
    PhpToken::tokenize('<?php '.$body),
    static fn (PhpToken $token): bool => $token->is(T_CONSTANT_ENCAPSED_STRING) && str_starts_with($token->text, "'/"),
);
$pattern = eval('return '.reset($patterns)->text.';');
$parts = ['&quot;', '&', ' ', ':', 'true', 'null', '-', '1', '.5', 'e3', '\\', 'x', ''];
$held = count($patterns) === 1;
$seen = [];
foreach ($parts as $a) {
    foreach ($parts as $b) {
        foreach ($parts as $c) {
            foreach ($parts as $d) {
                preg_replace_callback($pattern, static function (array $m) use (&$held, &$seen): string {
                    $held = $held && isset($m[1]) && (!isset($m[2]) || $m[1] === '' || $m[2] !== '') && ($m[1] !== '' || isset($m[3]));
                    $seen[count($m)] = true;

                    return '';
                }, $a.$b.$c.$d);
            }
        }
    }
}
ksort($seen);

return $held && array_keys($seen) === [2, 3, 4, 5];
