use super::*;
use ui::UiVisual;

fn button(id: &str, label: &str) -> TouchButton {
    TouchButton {
        id: id.into(),
        label: label.into(),
        anchor: Anchor::TopRight,
        offset: [4., 4.],
        size: [48., 18.],
    }
}

/// Paints the gameplay touch overlay and returns the largest painted text run, in glyphs.
fn widest_text(presentation: &mut UiPresentationRuntime) -> usize {
    let mut nodes = Vec::new();
    presentation
        .append_touch_controls(
            &UiRuntime::new(1),
            &mut nodes,
            &mut 0,
            TextMetrics::for_viewport([854, 480], ui::DpiScale::new(1.).unwrap(), None),
            [854., 480.],
        )
        .unwrap();
    nodes
        .iter()
        .filter_map(|node| match node.visual() {
            UiVisual::Text { layout, .. } => Some(layout.glyphs().len()),
            _ => None,
        })
        .max()
        .unwrap_or(0)
}

/// Labels that look like layout expressions still paint as their literal text.
#[test]
fn labels_paint_literally() {
    let mut presentation = crate::test_support::mini_engine_presentation();
    presentation.enable_touch_controls(true);
    presentation.set_mod_touch_buttons([(1, &button("demo", "(1 + 1)"))].into_iter());
    assert!(widest_text(&mut presentation) >= "(1+1)".len());
}

/// Only a change of a slot's owner or id advances the epoch that cancels held fingers.
#[test]
fn identity_changes_advance_the_epoch() {
    let mut presentation = crate::test_support::mini_engine_presentation();
    let (menu, open, other) = (
        button("a", "Menu"),
        button("a", "Open"),
        button("b", "Open"),
    );
    presentation.set_mod_touch_buttons([(1, &menu)].into_iter());
    let epoch = presentation.mod_touch_epoch();
    presentation.set_mod_touch_buttons([(1, &open)].into_iter());
    assert_eq!(presentation.mod_touch_epoch(), epoch);
    presentation.set_mod_touch_buttons([(2, &open)].into_iter());
    assert_ne!(presentation.mod_touch_epoch(), epoch);
    let epoch = presentation.mod_touch_epoch();
    presentation.set_mod_touch_buttons([(2, &other)].into_iter());
    assert_ne!(presentation.mod_touch_epoch(), epoch);
    let epoch = presentation.mod_touch_epoch();
    presentation.set_mod_touch_buttons(std::iter::empty());
    assert_ne!(presentation.mod_touch_epoch(), epoch);
}

/// A tap resolves through the presented slot to its owner token and button id.
#[test]
fn taps_resolve_to_presented_owners_and_ids() {
    let mut presentation = crate::test_support::mini_engine_presentation();
    let (a, b) = (button("a", "A"), button("b", "B"));
    presentation.set_mod_touch_buttons([(1, &a), (2, &b)].into_iter());
    presentation.complete_mod_touch_tap(touch::mod_button(1).unwrap());
    presentation.complete_mod_touch_tap(touch::JUMP);
    assert_eq!(presentation.take_mod_touch_taps(), [(2, "b".to_owned())]);
    assert!(presentation.take_mod_touch_taps().is_empty());
}

#[test]
fn blocked_owner_keeps_activation_but_reload_cannot_receive_stale_presses() {
    let mut presentation = crate::test_support::mini_engine_presentation();
    let menu = button("menu", "Build");
    presentation.set_mod_touch_buttons([(1, &menu)].into_iter());
    presentation.complete_mod_touch_tap(touch::mod_button(0).unwrap());
    let (owner, id) = presentation.take_mod_touch_taps().pop().unwrap();
    assert!(presentation.retry_mod_touch_tap(owner, id));
    assert_eq!(presentation.take_mod_touch_taps(), [(1, "menu".into())]);
    presentation.set_mod_touch_buttons([(2, &menu)].into_iter());
    assert!(!presentation.retry_mod_touch_tap(1, "menu".into()));
    assert!(presentation.take_mod_touch_taps().is_empty());
    for _ in 0..MAX_QUEUED_TOUCH_PRESSES {
        assert!(presentation.retry_mod_touch_tap(2, "menu".into()));
    }
    assert!(!presentation.retry_mod_touch_tap(2, "menu".into()));
}

#[test]
fn plain_mod_art_removes_pack_textures_from_idle_and_pressed_states() {
    let mut layout: serde_json::Value = serde_json::from_slice(LAYOUT).unwrap();
    plain_art(&mut layout);
    fn no_texture(value: &serde_json::Value) {
        match value {
            serde_json::Value::Object(map) => {
                assert!(!map.contains_key("texture"));
                for value in map.values() {
                    no_texture(value)
                }
            }
            serde_json::Value::Array(values) => {
                for value in values {
                    no_texture(value)
                }
            }
            _ => {}
        }
    }
    for key in ["mod_button_idle", "mod_button_held"] {
        no_texture(&layout[key]);
    }
    let state = &mut crate::test_support::mini_engine_presentation();
    state.enable_touch_controls(true);
    let control = button("layers", "Layers");
    state.set_mod_touch_buttons([(1, &control)].into_iter());
    // Build the same native catalog with the replacement art before painting it.
    let controls = layout["screen"]["controls"].as_array_mut().unwrap();
    append_nodes(controls, &[control]);
    let bytes = serde_json::to_vec(&layout).unwrap();
    let catalog = Catalog::from_files([
        ("ui/_global_variables.json", &b"{}"[..]),
        (
            "ui/_ui_defs.json",
            &br#"{"ui_defs":["ui/cinnabar_touch.json"]}"#[..],
        ),
        ("ui/cinnabar_touch.json", bytes.as_slice()),
    ])
    .unwrap()
    .with_paint_transforms();
    state.screens.touch.catalog = Some(Arc::new(catalog));
    assert!(widest_text(state) >= "Layers".len());
    state.hold_mod_touch_button(0);
    assert!(widest_text(state) >= "Layers".len());
}
