<?php

namespace Phpkit\Soundness;

const UNBOOTED = 3;

final class Stop extends \Error
{
}

final class Recorder
{
    private const MAX_DEPTH = 4;
    private const MAX_ITEMS = 40;
    private const MAX_VALUES = 48;
    private const GENERATED = "eval()'d code";
    private const REFUSED_ARGUMENT = '(): Argument #';
    private const TOO_FEW = 'Too few arguments to function ';
    private const MAX_STEPS = 4000;

    /** @var array<int, array<string, true>> */
    private array $seen = [];
    /** @var array<string, true> */
    private array $faults = [];
    /** @var array<class-string, string> */
    private array $lineages = [];
    private int $steps = 0;
    /** Whether a stop was thrown: PHP itself would not have got to what catches it. */
    private bool $stopped = false;

    /** @param resource $out */
    public function __construct(private string $target, private $out, private string $work)
    {
    }

    public function begin(int $call): void
    {
        $this->steps = 0;
        $this->stopped = false;
        fwrite($this->out, "call\t$call\n");
        fflush($this->out);
    }

    public function record(string $file, int $node, mixed $value, bool $overflows): mixed
    {
        if ($overflows && is_float($value) || ++$this->steps > self::MAX_STEPS) {
            throw $this->stop();
        }
        if (!$this->stopped && $file === $this->target && count($this->seen[$node] ?? []) < self::MAX_VALUES) {
            $described = $this->describe($value, 0);
            if (!isset($this->seen[$node][$described])) {
                $this->seen[$node][$described] = true;
                fwrite($this->out, "$node\t" . base64_encode($described) . "\n");
            }
        }

        return $value;
    }

    public function stop(string $why = ''): Stop
    {
        $this->stopped = true;

        return new Stop($why);
    }

    public function fault(string $file, int $line, string $message): void
    {
        if ($this->stopped) {
            return;
        }
        $fault = basename($file) . "\t$line\t" . base64_encode($message);
        if (!isset($this->faults[$fault])) {
            $this->faults[$fault] = true;
            fwrite($this->out, "fault\t$fault\n");
        }
    }

    public function escaped(\Throwable $e): void
    {
        fwrite($this->out, "stop\t" . base64_encode($e::class . ': ' . $e->getMessage()) . "\n");
        if ($e instanceof Stop || $e instanceof \AssertionError || !$e instanceof \Error) {
            return;
        }
        $called = preg_match('/, called in (.+) on line (\d+)$|passed in (.+) on line (\d+) and /', $e->getMessage(), $at, PREG_UNMATCHED_AS_NULL);
        [$file, $line] = $called ? [$at[1] ?? $at[3], (int) ($at[2] ?? $at[4])] : $this->origin($e);
        $this->fault($file, $line, $e::class . ': ' . $e->getMessage());
    }

    /**
     * Where an error comes from: the call a builtin made for code that did not
     * accept the arguments is where the code calling that builtin is.
     *
     * @return array{string, int}
     */
    private function origin(\Throwable $e): array
    {
        $trace = $e->getTrace();
        if (isset($trace[0]) && !isset($trace[0]['file']) && $this->refusesArguments($trace[0], $e->getMessage())) {
            foreach ($trace as $frame) {
                if (isset($frame['file'], $frame['line'])) {
                    return [$frame['file'], $frame['line']];
                }
            }
        }

        return [$e->getFile(), $e->getLine()];
    }

    /** @param array{function: string, class?: string} $frame */
    private function refusesArguments(array $frame, string $message): bool
    {
        $name = isset($frame['class']) ? $frame['class'] . '::' . $frame['function'] : $frame['function'];

        return str_starts_with($message, $name . self::REFUSED_ARGUMENT) || str_starts_with($message, self::TOO_FEW . $name . '(');
    }

    /** Names a class made at run time together with what it extends. */
    private function lineage(string $class): string
    {
        return $this->lineages[$class] ??= $this->generated((string) (new \ReflectionClass($class))->getFileName())
            ? implode('|', [$class, ...class_parents($class), ...class_implements($class)])
            : $class;
    }

    private function generated(string $file): bool
    {
        return str_contains($file, self::GENERATED) || str_starts_with($file, $this->work);
    }

    private function describe(mixed $value, int $depth): string
    {
        switch (true) {
            case $value === null:
                return 'n';
            case is_bool($value):
                return $value ? 't' : 'f';
            case is_int($value):
                return "i$value;";
            case is_float($value):
                return 'd' . bin2hex(pack('E', $value)) . ';';
            case is_string($value):
                return (is_callable($value) ? 'S' : 's') . strlen($value) . ':' . $value;
            case is_array($value):
                if ($depth >= self::MAX_DEPTH || count($value) > self::MAX_ITEMS) {
                    return 'u';
                }
                $items = '';
                foreach ($value as $key => $item) {
                    $items .= $this->describe($key, $depth + 1) . $this->describe($item, $depth + 1);
                }

                return (is_callable($value) ? 'A' : 'a') . count($value) . ':' . $items;
            case $value instanceof \UnitEnum:
                $case = $value::class . '::' . $value->name;

                return 'e' . strlen($case) . ':' . $case;
            case is_object($value):
                $class = $this->lineage($value::class);

                return (is_callable($value) ? 'O' : 'o') . strlen($class) . ':' . $class;
        }

        return 'r';
    }
}

function seen(string $file, int $node, mixed $value, bool $overflows = false): mixed
{
    return $GLOBALS['phpkit recorder']->record($file, $node, $value, $overflows);
}

function drain(mixed $result): void
{
    if ($result instanceof \Generator) {
        $result->current();
    }
}

function boot(string $root, string $vendor, string $work): void
{
    if (is_file("$root/functions.php")) {
        require "$root/functions.php";
    }
    require "$vendor/autoload.php";
    require "$root/bootstrap.php";
    restore_exception_handler();
}

// Relay handles a crash by running the same instruction again, without end.
pcntl_signal(SIGSEGV, SIG_DFL);
[, $dir, $target, $first] = $argv;
error_reporting(E_ALL);
set_error_handler(static function (int $level, string $message, string $file, int $line): bool {
    if (error_reporting() & $level & ~(E_DEPRECATED | E_USER_DEPRECATED | E_USER_WARNING | E_USER_NOTICE | E_USER_ERROR)) {
        $GLOBALS['phpkit recorder']->fault($file, $line, $message);
        throw $GLOBALS['phpkit recorder']->stop($message);
    }

    return true;
});
$GLOBALS['phpkit recorder'] = new Recorder("$dir/$target", fopen("$dir/$target.out", 'a'), getcwd() . '/');
$recorder = $GLOBALS['phpkit recorder'];
ob_start(static function () use ($recorder): string {
    $last = error_get_last();
    if ($last !== null && $last['type'] & (E_ERROR | E_PARSE | E_COMPILE_ERROR)) {
        $recorder->fault($last['file'], $last['line'], $last['message']);
    }

    return '';
}, 4096);
unset($recorder);
/** @var array<string, string> $classes */
$classes = require "$dir/classes.php";
spl_autoload_register(static function (string $class) use ($classes, $dir): void {
    if (isset($classes[strtolower($class)])) {
        require_once $dir . '/' . $classes[strtolower($class)];
    }
});
if (isset($argv[5])) {
    try {
        boot($argv[4], $argv[5], getcwd());
    } catch (\Throwable $e) {
        fwrite(STDERR, $e);
        exit(UNBOOTED);
    }
}
$GLOBALS['phpkit recorder']->begin(-1);
foreach (require "$dir/$target.loads" as $loaded) {
    try {
        require_once "$dir/$loaded";
    } catch (\Throwable $e) {
        $GLOBALS['phpkit recorder']->escaped($e);
    }
}
try {
    require_once "$dir/$target";
} catch (\Throwable $e) {
    $GLOBALS['phpkit recorder']->escaped($e);
}
$calls = require "$dir/$target.calls";
for ($i = (int) $first; $i < count($calls); $i++) {
    $GLOBALS['phpkit recorder']->begin($i);
    try {
        drain($calls[$i]());
    } catch (\Throwable $e) {
        $GLOBALS['phpkit recorder']->escaped($e);
    }
}
$GLOBALS['phpkit recorder']->begin(count($calls));
