<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

use Illuminate\Database\Eloquent\Model;

/**
 * An Eloquent subject whose columns exist only as attributes.
 *
 * WHY A FIXTURE LIKE THIS IS MANDATORY, NOT CONVENIENT
 * ---------------------------------------------------
 * Every id probe in this package used to be guarded by `property_exists($user,
 * 'id')`. That guard is false for every column of an Eloquent model, because a
 * model holds its columns in an internal array and serves them through __get.
 * The guard is TRUE for a declared property — so a stdClass or a TestUser with
 * `public readonly string $id` walks straight through the probe and never
 * reaches the broken fallback.
 *
 * That is why a full suite of id tests could sit at 77 green while the probe was
 * wrong for every real Eloquent host: the fixture was the one subject shape the
 * bug cannot reach. `property_exists` returning true for these fixtures was not
 * the tests passing — it was the tests being unable to fail.
 *
 * So every subject in IdProbeRemediationTest is built here, from
 * setRawAttributes, and the assertion is stated in terms of the column value.
 * If someone reintroduces the probe, these are the cases that go red.
 */
final class ProbeSubject extends Model
{
    protected $guarded = [];

    /**
     * Eloquent casts the key to int unless the model declares otherwise, so a
     * string-keyed host sets keyType='string'. Both shapes are offered here
     * because the reader must serve each host the value that host declared —
     * an int-keyed model asked for id 'u_zhang' really does hold int(0) there.
     *
     * @param  array<string, mixed>  $attributes
     */
    public function __construct(array $attributes = [], bool $stringKey = false)
    {
        if ($stringKey) {
            $this->keyType = 'string';
            $this->incrementing = false;
        }

        parent::__construct();

        $this->setRawAttributes($attributes);
    }

    public static function withStringKey(array $attributes = []): self
    {
        return new self($attributes, stringKey: true);
    }
}

/**
 * A distinct entity class, so a propagation rule has a to_entity that differs
 * from its from_entity.
 */
final class ProbeChild extends Model
{
    protected $guarded = [];

    protected $keyType = 'string';

    public $incrementing = false;

    /**
     * @param  array<string, mixed>  $attributes
     */
    public function __construct(array $attributes = [])
    {
        parent::__construct();

        $this->setRawAttributes($attributes);
    }
}