fn main() {
    tauri::Builder::default()
        .run(tauri::generate_context!())
        .expect("Fenlow Admin could not start");
}
