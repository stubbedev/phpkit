<?php

namespace HeredocPatterns;

final class J
{
    private const RE = <<<'EOF'
    /(
        [\xC0-\xC1] # Invalid
        | [\xF5-\xFF] # Invalid
        | \xE0[\x80-\x9F] # Overlong
    )/x
    EOF;

    public static function scrub(string $s): ?string
    {
        return preg_replace_callback(self::RE, static fn(array $m): string => 'a' . bin2hex($m[0] ?? ''), $s);
    }
}

class K
{
    const NOWDOC = <<<'EOF'
        /(a)/
        EOF;
    const HEREDOC = <<<EOF
/(a\t)$/
EOF;

    public function groups(string $s, string $t): void
    {
        if (preg_match(self::NOWDOC, $s, $m)) {
            echo $m[1] ?? 'none';
        }
        if (preg_match(self::HEREDOC, $s, $m)) {
            echo $m[1] ?? 'none';
        }
        if (preg_match(<<<EOF
            /($t)/
            EOF, $s, $m)) {
            echo $m[1] ?? 'none';
        }
    }
}
