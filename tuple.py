from dataclasses import dataclass
import unittest

@dataclass(frozen=True)
class Tuple:
    x: float
    y: float
    z: float
    w: float

    @classmethod
    def point(cls, x, y, z):
        return cls(x, y, z, 1.0)
    
    @classmethod
    def vector(cls, x, y, z):
        return cls(x, y, z, 0.0)

    @property
    def is_point(self):
        return self.w == 1.0
    
    @property
    def is_vector(self):
        return self.w == 0.0
    
class TestTuple(unittest.TestCase):
    def test_tuple(self):
        tests = [
            {
                "name": "is a point",
                "tuple": Tuple(4.3, -4.2, 3.1, 1.0),
                "expected_point": True,
                "expected_vector": False,
            },
            {
                "name": "is a vector",
                "tuple": Tuple(4.3, -4.2, 3.1, 0.0),
                "expected_point": False,
                "expected_vector": True,
            },
            {
                "name": "is a point, point constructor",
                "tuple": Tuple.point(4.3, -4.2, 3.1),
                "expected_point": True,
                "expected_vector": False,
            },
            {
                "name": "is a vector, vector constructor",
                "tuple": Tuple.vector(4.3, -4.2, 3.1),
                "expected_point": False,
                "expected_vector": True,
            },
        ]
        for t in tests:
            with self.subTest(name=t["name"]):
                self.assertEqual(t["tuple"].is_point, t["expected_point"])
                self.assertEqual(t["tuple"].is_vector, t["expected_vector"])

if __name__ == "__main__":
    unittest.main()