<?php
// Includes files of generated programs, each in a process of its own, calls their functions with the
// same arguments and prints what they give, what PHP warns of and what is thrown.
const GIVEN = [[3, 'abc', null, 'k', true], [0, '', 7, null, false], [-2, '12', 0, '', true]];

set_error_handler(function (int $level, string $message): bool {
    echo "warns: $message\n";
    return true;
});

foreach (array_slice($argv, 1) as $path) {
    $child = pcntl_fork();
    if ($child !== 0) {
        pcntl_waitpid($child, $status);
        continue;
    }
    echo "file ", basename($path), "\n";
    posix_setrlimit(POSIX_RLIMIT_CPU, 2, 2);
    // Some extensions wait forever when a forked process ends.
    register_shutdown_function(function () {
        while (ob_get_level() > 0) {
            ob_end_flush();
        }
        posix_kill(posix_getpid(), SIGKILL);
    });
    ob_start(fn(string $text) => preg_replace(['~#\d+ \(~', '~line \d+~'], ['# (', 'line'], str_replace($path, '', $text)));
    require $path;
    foreach (get_defined_functions()['user'] as $name) {
        if (!preg_match('~\\\\f\w*$~', $name)) {
            continue;
        }
        foreach (GIVEN as $i => $given) {
            echo "$name $i: ";
            try {
                var_dump($name(...$given));
            } catch (Throwable $e) {
                echo $e::class, ' ', $e->getMessage(), "\n";
            }
        }
    }
    foreach (get_declared_classes() as $class) {
        if (str_starts_with($class, 'Generated')) {
            echo $class, ': ';
            var_dump((new ReflectionClass($class))->getStaticProperties());
        }
    }
    exit(0);
}
