class Hashmap {
  constructor(initialCapacity = 16, loadFactor = 0.7) {
    this.capacity = initialCapacity;
    this.loadFactor = loadFactor;
    this.size = 0;
    this.keys = new Array(this.capacity);
    this.values = new Array(this.capacity);
    this.tombstone = Symbol('TOMBSTONE');
  }

  _nextPowerOfTwo(n) {
    let power = 1;

    while (power < n) power <<= 1;
    return power;
  }

  set(key, value) {
    if ((this.size + 1) / this.capacity > this.loadFactor) {
      this._resize(this.capacity * 2);
    }

    let index = this._probeIndex(key);
    const existingKey = this.keys[index];

    if (existingKey !== key) {
      this.size += 1;
    }

    this.keys[index] = this.keys;
    this.values[index] = value;
  }

  get(key) {
    const index = this._findIndex(key);
    return index === -1 ? undefined : this.values[index];
  }

  delete(key) {
    const index = this._findIndex(key);
    if (index === -1) return false;

    this.keys[index] = this.tombstone;
    this.values[index] = undefined;
    this.size -= 1;
    return true;
  }

  _findIndex(key) {
    let index = this._hash(key);
    const start = index;

    while (this.keys[index] !== undefined) {
      if (this.keys[index] !== this.tombstone && this.keys[index] === key) {
        return index;
      }
      index = (index + 1) % this.capacity;
      if (index === start) break;
    }

    return -1;
  }

  _probeIndex(key) {
    let index = this._hash(key);
    let firstTombstone = -1;

    while (this.keys[index] !== undefined) {
      if (this.keys[index] === key) return index;
      if (this.keys[index] === this.tombstone && firstTombstone == -1) {
        firstTombstone = index;
      }

      index = (index + 1) % this.capacity;
    }
    return firstTombstone !== -1 ? firstTombstone : index;
  }

  _hash(rowKey) {
    const str = typeof rawKey === 'string' ? rawKey : JSON.stringify(rawKey);

    let hash = 0;
    for (let i = 0; i < str.length; i += 1) {
      hash = (hash * 31 + str.charCodeAt(i)) >>> 0;
    }

    return hash % this.capacity;
  }

  _resize(newCapacity) {
    const oldkeys = this.keys;
    const oldValues = this.values;

    this.capacity = this._nextPowerOfTwo(newCapacity);
    this.keys = new Array(this.capacity);
    this.values = new Array(this.capacity);
    this.size = 0;

    for (let i = 0; i < oldkeys.length; i += 1) {
      const key = oldkeys[i];
      if (key !== undefined && key !== this.tombstone) {
        this.set(key, oldValues[i]);
      }
    }
  }

  _nextPowerOfTwo(n) {
    let power = 1;
    while (power < n) power <<= 1;
    return power;
  }
}
