export class BidStack<T> {
  private readonly items: T[];

  constructor(initialItems: T[] = []) {
    this.items = [...initialItems];
  }

  push(item: T): BidStack<T> {
    return new BidStack([...this.items, item]);
  }

  pop(): { value: T | undefined; stack: BidStack<T> } {
    if (this.items.length === 0) {
      return { value: undefined, stack: this };
    }

    const nextItems = [...this.items];
    const value = nextItems.pop();

    return {
      value,
      stack: new BidStack(nextItems),
    };
  }

  peek(): T | undefined {
    return this.items[this.items.length - 1];
  }

  size(): number {
    return this.items.length;
  }

  toArray(options: { topFirst?: boolean } = {}): T[] {
    if (options.topFirst) {
      return [...this.items].reverse();
    }

    return [...this.items];
  }

  serialize(): T[] {
    return [...this.items];
  }

  static from<U>(items: U[]): BidStack<U> {
    return new BidStack(items);
  }
}
