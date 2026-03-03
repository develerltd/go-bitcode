use bitcode::{Decode, Encode};
use std::collections::BTreeMap;
use std::fs;
use std::path::Path;

#[derive(Encode, Decode)]
struct SimpleStruct {
    x: u32,
    y: u32,
}

#[derive(Encode, Decode)]
struct NestedStruct {
    name: String,
    values: Vec<u32>,
    inner: SimpleStruct,
}

#[derive(Encode, Decode)]
struct AllPrimitives {
    b: bool,
    u8_val: u8,
    i8_val: i8,
    u16_val: u16,
    i16_val: i16,
    u32_val: u32,
    i32_val: i32,
    u64_val: u64,
    i64_val: i64,
    f32_val: f32,
    f64_val: f64,
}

#[derive(Encode, Decode)]
struct WithOption {
    value: Option<u32>,
}

#[derive(Encode, Decode)]
struct WithVec {
    items: Vec<u32>,
}

#[derive(Encode, Decode)]
struct WithString {
    text: String,
}

#[derive(Encode, Decode)]
struct WithMap {
    data: BTreeMap<String, i32>,
}

#[derive(Encode, Decode)]
struct WithArray {
    arr: [u32; 3],
}

#[derive(Encode, Decode)]
struct WithNestedVec {
    items: Vec<SimpleStruct>,
}

#[derive(Encode, Decode)]
enum Shape {
    Circle { radius: f32 },
    Rect { w: f32, h: f32 },
}

#[derive(Encode, Decode)]
struct WithEnum {
    shape: Shape,
}

fn write_vector(dir: &Path, name: &str, data: &[u8]) {
    let path = dir.join(format!("{}.bin", name));
    fs::write(&path, data).unwrap();
    println!("  {} ({} bytes): {:?}", name, data.len(), data);
}

fn main() {
    let dir = Path::new("../../testdata");
    fs::create_dir_all(dir).unwrap();

    println!("Generating test vectors...\n");

    // Single primitives
    write_vector(dir, "bool_true", &bitcode::encode(&true));
    write_vector(dir, "bool_false", &bitcode::encode(&false));
    write_vector(dir, "u8_0", &bitcode::encode(&0u8));
    write_vector(dir, "u8_255", &bitcode::encode(&255u8));
    write_vector(dir, "i8_0", &bitcode::encode(&0i8));
    write_vector(dir, "i8_neg1", &bitcode::encode(&(-1i8)));
    write_vector(dir, "i8_127", &bitcode::encode(&127i8));
    write_vector(dir, "i8_neg128", &bitcode::encode(&(-128i8)));
    write_vector(dir, "u16_0", &bitcode::encode(&0u16));
    write_vector(dir, "u16_1234", &bitcode::encode(&1234u16));
    write_vector(dir, "u16_max", &bitcode::encode(&u16::MAX));
    write_vector(dir, "i16_neg1", &bitcode::encode(&(-1i16)));
    write_vector(dir, "u32_0", &bitcode::encode(&0u32));
    write_vector(dir, "u32_42", &bitcode::encode(&42u32));
    write_vector(dir, "u32_max", &bitcode::encode(&u32::MAX));
    write_vector(dir, "i32_neg1", &bitcode::encode(&(-1i32)));
    write_vector(dir, "u64_0", &bitcode::encode(&0u64));
    write_vector(dir, "u64_42", &bitcode::encode(&42u64));
    write_vector(dir, "u64_max", &bitcode::encode(&u64::MAX));
    write_vector(dir, "i64_neg1", &bitcode::encode(&(-1i64)));
    write_vector(dir, "f32_0", &bitcode::encode(&0.0f32));
    write_vector(dir, "f32_1_5", &bitcode::encode(&1.5f32));
    write_vector(dir, "f32_neg1_5", &bitcode::encode(&(-1.5f32)));
    write_vector(dir, "f64_0", &bitcode::encode(&0.0f64));
    write_vector(dir, "f64_1_5", &bitcode::encode(&1.5f64));

    // Strings
    write_vector(dir, "string_empty", &bitcode::encode(&String::new()));
    write_vector(dir, "string_hello", &bitcode::encode(&"hello".to_string()));
    write_vector(dir, "string_unicode", &bitcode::encode(&"日本語".to_string()));

    // Structs
    write_vector(dir, "simple_struct", &bitcode::encode(&SimpleStruct { x: 10, y: 20 }));
    write_vector(dir, "nested_struct", &bitcode::encode(&NestedStruct {
        name: "test".to_string(),
        values: vec![1, 2, 3],
        inner: SimpleStruct { x: 42, y: 99 },
    }));

    // All primitives
    write_vector(dir, "all_primitives", &bitcode::encode(&AllPrimitives {
        b: true,
        u8_val: 42,
        i8_val: -1,
        u16_val: 1000,
        i16_val: -500,
        u32_val: 100000,
        i32_val: -100000,
        u64_val: 1000000000000,
        i64_val: -1000000000000,
        f32_val: 3.14,
        f64_val: 2.71828,
    }));

    // Option
    write_vector(dir, "option_none", &bitcode::encode(&None::<u32>));
    write_vector(dir, "option_some_42", &bitcode::encode(&Some(42u32)));

    // Vec
    write_vector(dir, "vec_empty", &bitcode::encode(&Vec::<u32>::new()));
    write_vector(dir, "vec_u32_123", &bitcode::encode(&vec![1u32, 2, 3]));
    write_vector(dir, "vec_string", &bitcode::encode(&vec!["hello".to_string(), "world".to_string()]));

    // Array
    write_vector(dir, "array_u32_3", &bitcode::encode(&[1u32, 2, 3]));

    // Map
    let mut map1 = BTreeMap::new();
    map1.insert("a".to_string(), 1i32);
    map1.insert("b".to_string(), 2i32);
    write_vector(dir, "map_string_i32", &bitcode::encode(&map1));

    // Nested vec of structs
    write_vector(dir, "vec_structs", &bitcode::encode(&vec![
        SimpleStruct { x: 1, y: 10 },
        SimpleStruct { x: 2, y: 20 },
        SimpleStruct { x: 3, y: 30 },
    ]));

    // WithOption struct
    write_vector(dir, "with_option_none", &bitcode::encode(&WithOption { value: None }));
    write_vector(dir, "with_option_some", &bitcode::encode(&WithOption { value: Some(42) }));

    // WithEnum struct
    write_vector(dir, "with_enum_circle", &bitcode::encode(&WithEnum {
        shape: Shape::Circle { radius: 1.5 },
    }));
    write_vector(dir, "with_enum_rect", &bitcode::encode(&WithEnum {
        shape: Shape::Rect { w: 3.0, h: 4.0 },
    }));

    // Empty map
    write_vector(dir, "map_empty", &bitcode::encode(&BTreeMap::<String, i32>::new()));

    // Bytes (Vec<u8>)
    write_vector(dir, "vec_u8", &bitcode::encode(&vec![1u8, 2, 3, 4, 5]));

    println!("\nDone! Generated {} test vectors.", dir.read_dir().unwrap().count());
}
