use std::env;
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
#[repr(u8)]
enum ColorMode{Auto=0,Off=1,On=2}
fn resolve(color_arg:Option<&str>)->ColorMode{
 if env::var("NO_COLOR").is_ok_and(|v|!v.is_empty()){ColorMode::Off}
 else if env::var("TERM").is_ok_and(|v|v.eq_ignore_ascii_case("dumb")){ColorMode::Off}
 else if env::var("CLICOLOR").is_ok_and(|v|v=="0"){ColorMode::Off}
 else if color_arg==Some("never"){ColorMode::Off}
 else if color_arg==Some("always"){ColorMode::On}
 else if env::var("FORCE_COLOR").is_ok_and(|v|!v.is_empty()&&v!="0") || env::var("CLICOLOR_FORCE").is_ok_and(|v|!v.is_empty()&&v!="0"){ColorMode::On}
 else{ColorMode::Auto}
}
#[test]fn priority_matrix(){
 let keys=["NO_COLOR","TERM","CLICOLOR","FORCE_COLOR","CLICOLOR_FORCE"];
 let cases=[
 ("NO_COLOR=0 beats force",[("NO_COLOR","0"),("FORCE_COLOR","1")].as_slice(),None,ColorMode::Off),
 ("empty NO_COLOR ignored",[("NO_COLOR","")].as_slice(),None,ColorMode::Auto),
 ("dumb beats force",[("TERM","DUMB"),("FORCE_COLOR","1")].as_slice(),None,ColorMode::Off),
 ("CLICOLOR off beats CLI",[("CLICOLOR","0")].as_slice(),Some("always"),ColorMode::Off),
 ("never beats force",[("FORCE_COLOR","1")].as_slice(),Some("never"),ColorMode::Off),
 ("always enables",[].as_slice(),Some("always"),ColorMode::On),
 ("force nonzero enables",[("FORCE_COLOR","1")].as_slice(),Some("auto"),ColorMode::On),
 ("force zero ignored",[("FORCE_COLOR","0")].as_slice(),Some("auto"),ColorMode::Auto),
 ("clicolor force enables",[("CLICOLOR_FORCE","true")].as_slice(),Some("auto"),ColorMode::On),
 ];
 for (name,envs,arg,want) in cases {let old:Vec<_>=keys.iter().map(|k|(*k,env::var(k).ok())).collect();for k in keys{env::remove_var(k);}for (k,v) in envs{env::set_var(k,v);}assert_eq!(resolve(arg),want,"{name}");for (k,v) in old{if let Some(v)=v{env::set_var(k,v)}else{env::remove_var(k)}}}
}
fn main(){}
