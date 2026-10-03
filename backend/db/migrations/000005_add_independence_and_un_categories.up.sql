-- Independence is a category-specific fact, not a global eligibility filter.
INSERT INTO categories (game_mode,slug,label,group_key,rule_type,rule_value) VALUES
 ('geography','independent','País independente','independence','independent','true'),
 ('geography','non-independent','Território não independente','independence','independent','false'),
 ('geography','un-member','Membro da ONU','un-membership','un_member','true'),
 ('geography','not-un-member','Não é membro da ONU','un-membership','un_member','false');
