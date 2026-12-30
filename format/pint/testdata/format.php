    static $fixers, $linter;
    if (!$fixers) {
        error_reporting(E_ALL & ~E_DEPRECATED);
        require_once $argv[1];
        $rules = new PhpCsFixer\RuleSet\RuleSet(json_decode(file_get_contents($argv[2]), true)[$argv[3]]);
        $fixers = (new PhpCsFixer\FixerFactory)->registerBuiltInFixers()
            ->setWhitespacesConfig(new PhpCsFixer\WhitespacesFixerConfig('    ', "\n"))
            ->useRuleSet($rules)->getFixers();
        $linter = new PhpCsFixer\Linter\TokenizerLinter;
    }
    try {
        $linter->lintSource($source)->check();
        PhpCsFixer\Tokenizer\Tokens::clearCache();
        $tokens = PhpCsFixer\Tokenizer\Tokens::fromCode($source);
        $file = new SplFileInfo($path);
        foreach ($fixers as $fixer) {
            if (!$fixer->supports($file) || !$fixer->isCandidate($tokens)) {
                continue;
            }
            $fixer->fix($file, $tokens);
            if ($tokens->isChanged()) {
                $tokens->clearEmptyTokens();
                $tokens->clearChanged();
            }
        }
        $made = $tokens->generateCode();
        $linter->lintSource($made)->check();
        echo $path, "\t", base64_encode($made), "\n";
    } catch (Throwable $e) {
        echo $path, "\t", "\n";
    }
