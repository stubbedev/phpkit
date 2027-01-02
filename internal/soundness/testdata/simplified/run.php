    $ends ??= (static function () use (&$path) {
        register_shutdown_function(static function () use (&$path): void {
            if (error_get_last() !== null) {
                while (ob_get_level() > 0) {
                    ob_end_clean();
                }
                echo $path, "\tfatal: stopped\n";
            }
        });

        return true;
    })();
    ini_set('memory_limit', '512M');
    set_time_limit(1);
    $said = [];
    set_error_handler(static function (int $level, string $message) use (&$said): bool {
        $said[] = "warned: $message";

        return true;
    });
    $known = get_defined_functions()['user'];
    $source === '' || eval('?>' . $source);
    foreach (array_diff(get_defined_functions()['user'], $known) as $name) {
        if (!preg_match('/\\\\f\d+$/', $name)) {
            continue;
        }
        foreach ([[0, '', null, null, false], [1, 'a', 2, 'k', true], [-7, '12', 0, '', true], [5, 'x y', null, 'a', false]] as $with) {
            ob_start();
            try {
                var_dump($name(...$with));
            } catch (Throwable $e) {
                echo get_class($e), ': ', $e->getMessage();
            }
            $said[] = ob_get_clean();
        }
    }
    restore_error_handler();
    $text = preg_replace(['/#\d+ /', '/\{closure:[^}]*\}|closure:\S+/', '/ (called|defined)? ?in \S+( : eval\(\)\'d code)? on line \d+/', '/["\'](name|file|line)["\'].*/'], ['', 'closure', '', ''], implode("\n", $said));
    echo $path, "\t", strtr($text, ["\n" => '\n', "\r" => '\r', "\t" => '\t']), "\n";
