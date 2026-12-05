// A TypeScript sample
interface User<T extends string = string> {
  readonly id: number;
  name: T;
  tags?: string[];
}

type Result = User | null;

export class Store {
  private users: Map<number, User> = new Map();

  find(id: number): Result {
    return this.users.get(id) ?? null;
  }
}

enum Colour { Red = 'red', Blue = 'blue' }
